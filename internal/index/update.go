package index

import (
	"errors"

	"docindex/internal/doc"
	"docindex/internal/segment"
	"docindex/internal/store"
	"docindex/internal/token"
)

var (
	ErrNotFound = errors.New("document not found")
	ErrTerminal = errors.New("document is in a terminal state")
)

// Update stores a new version of a document.
//
// Ordering contract: the new version's postings are appended first; only after
// that append succeeds are the old version's postings retired, and only then is
// the registry version (and new content) durably written. The old version is
// superseded by retire only once the new version is already in the index, so a
// failure mid-update never leaves the document visible zero times. Retire is
// scoped to versions below the new one, so the freshly written postings are
// never retired together with the superseded set.
func Update(state *store.State, id, title, body string) (*store.Document, error) {
	d, ok := state.Document(id)
	if !ok {
		return nil, ErrNotFound
	}
	if doc.Terminal(d) {
		return nil, ErrTerminal
	}
	next := doc.NextVersion(d)
	counts := token.Counts(title + " " + body)
	seg, err := segment.Open(state)
	if err != nil {
		return nil, err
	}
	// Append the new version's postings before touching the old set. If this
	// fails, the old version stays visible exactly once and nothing changed.
	if err := Append(state, seg.ID, BuildPostings(id, next, counts)); err != nil {
		return nil, err
	}
	// The new version is now in the index, so retire only the superseded
	// postings. Version-scoped retire keeps the new version visible.
	if err := RetireBefore(state, id, next); err != nil {
		return nil, err
	}
	// Set the new content before bumping the durable version, so ApplyVersion's
	// single durable write carries the new title/body and a restart never
	// reads a new version number with old content.
	d.Title = title
	d.Body = body
	if err := doc.ApplyVersion(state, d, next); err != nil {
		return nil, err
	}
	return d, nil
}
