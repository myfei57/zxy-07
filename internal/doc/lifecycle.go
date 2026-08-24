package doc

import (
	"time"

	"docindex/internal/store"
)

// Delete marks a document as deleted and records the terminal transition.
func Delete(state *store.State, id string) (*store.Document, error) {
	d, ok := state.Document(id)
	if !ok {
		return nil, ErrNotFound
	}
	if !IsActive(d) {
		return nil, ErrTerminal
	}
	d.Status = store.DocDeleted
	d.UpdatedAt = time.Now().UTC()
	if err := state.PutDocument(d); err != nil {
		return nil, err
	}
	return d, nil
}

// Purge marks a document as purged (fully removed from the index).
func Purge(state *store.State, id string) error {
	d, ok := state.Document(id)
	if !ok {
		return ErrNotFound
	}
	if d.Status != store.DocDeleted {
		return ErrTerminal
	}
	d.Status = store.DocPurged
	d.UpdatedAt = time.Now().UTC()
	return state.PutDocument(d)
}

// NextVersion computes the next version number for a document.
func NextVersion(d *store.Document) int {
	if d == nil {
		return 1
	}
	return d.Version + 1
}

// ApplyVersion bumps the durable registry version and status to updated.
func ApplyVersion(state *store.State, d *store.Document, next int) error {
	d.Version = next
	d.Status = store.DocUpdated
	d.UpdatedAt = time.Now().UTC()
	return state.PutDocument(d)
}

// Terminal reports whether the document is deleted or purged.
func Terminal(d *store.Document) bool {
	return d != nil && (d.Status == store.DocDeleted || d.Status == store.DocPurged)
}
