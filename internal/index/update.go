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
// Ordering contract: the registry version is bumped durably first; only then
// are the old postings retired and the new postings appended. If the durable
// registry write fails the whole update aborts before any posting changes, so
// the old version stays visible exactly once.
func Update(state *store.State, id, title, body string) (*store.Document, error) {
	d, ok := state.Document(id)
	if !ok {
		return nil, ErrNotFound
	}
	if doc.Terminal(d) {
		return nil, ErrTerminal
	}
	next := doc.NextVersion(d)
	if err := doc.ApplyVersion(state, d, next); err != nil {
		return nil, err
	}
	if err := Retire(state, id); err != nil {
		return nil, err
	}
	counts := token.Counts(title + " " + body)
	seg, err := segment.Open(state)
	if err != nil {
		return nil, err
	}
	if err := Append(state, seg.ID, BuildPostings(id, next, counts)); err != nil {
		return nil, err
	}
	d.Title = title
	d.Body = body
	return d, nil
}
