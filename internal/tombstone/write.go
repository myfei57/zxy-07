package tombstone

import (
	"errors"
	"time"

	"docindex/internal/doc"
	"docindex/internal/store"
)

var (
	ErrNotFound = errors.New("document not found")
	ErrTerminal = errors.New("document is already deleted")
)

// Delete writes a tombstone for a document and marks it deleted.
func Delete(state *store.State, docID string) error {
	d, ok := state.Document(docID)
	if !ok {
		return ErrNotFound
	}
	if !doc.IsActive(d) {
		return ErrTerminal
	}
	t := &store.Tombstone{
		DocID:     docID,
		DeletedAt: time.Now().UTC(),
	}
	if err := state.PutTombstone(t); err != nil {
		return err
	}
	_, err := doc.Delete(state, docID)
	return err
}
