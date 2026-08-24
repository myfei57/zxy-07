package ingest

import (
	"errors"

	"docindex/internal/doc"
	"docindex/internal/index"
	"docindex/internal/quota"
	"docindex/internal/segment"
	"docindex/internal/store"
	"docindex/internal/token"
)

var ErrQuota = errors.New("index quota exceeded")

// Accept ingests one document: checks quota before any index write, registers
// the document, tokenizes the text and appends the postings to the open segment.
func Accept(state *store.State, title, body string) (*store.Document, error) {
	size := int64(len(title) + len(body))
	if err := quota.Check(state, size); err != nil {
		return nil, ErrQuota
	}
	d, err := doc.Register(state, title, body)
	if err != nil {
		return nil, err
	}
	seg, err := segment.Open(state)
	if err != nil {
		return nil, err
	}
	counts := token.Counts(title + " " + body)
	if err := index.Append(state, seg.ID, index.BuildPostings(d.ID, d.Version, counts)); err != nil {
		return nil, err
	}
	if err := quota.Reserve(state, size); err != nil {
		return nil, err
	}
	if err := doc.MarkIndexed(state, d.ID); err != nil {
		return nil, err
	}
	return d, nil
}
