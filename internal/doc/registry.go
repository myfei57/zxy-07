package doc

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"docindex/internal/store"
)

var (
	ErrNotFound = errors.New("document not found")
	ErrTerminal = errors.New("document is in a terminal state")
)

// Register creates a new document in pending state.
func Register(state *store.State, title, body string) (*store.Document, error) {
	now := time.Now().UTC()
	d := &store.Document{
		ID:        uuid.NewString(),
		Title:     title,
		Body:      body,
		Status:    store.DocPending,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := state.PutDocument(d); err != nil {
		return nil, err
	}
	return d, nil
}

// MarkIndexed moves a document from pending to indexed.
func MarkIndexed(state *store.State, id string) error {
	d, ok := state.Document(id)
	if !ok {
		return ErrNotFound
	}
	if d.Status != store.DocPending {
		return nil
	}
	d.Status = store.DocIndexed
	return state.PutDocument(d)
}

// IsActive reports whether a document may appear in query results.
func IsActive(d *store.Document) bool {
	if d == nil {
		return false
	}
	return d.Status != store.DocDeleted && d.Status != store.DocPurged
}
