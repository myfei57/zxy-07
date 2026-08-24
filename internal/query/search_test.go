package query

import (
	"path/filepath"
	"testing"

	"docindex/internal/ingest"
	"docindex/internal/refresh"
	"docindex/internal/store"
	"docindex/internal/tombstone"
)

// newTestState returns a State backed by a temp data dir.
func newTestState(t *testing.T) *store.State {
	t.Helper()
	dir := t.TempDir()
	// PutPostings/SaveJSON write into subdirectories of root; using the temp
	// dir as root keeps the test self-contained and avoids leaking files.
	state := store.NewState(filepath.Join(dir, "data"))
	return state
}

// TestSearchExcludesDeletedDocuments is the regression test for the bug where
// deleting a document only wrote a tombstone but the query path never read it,
// so deleted documents kept showing up in search results.
func TestSearchExcludesDeletedDocuments(t *testing.T) {
	state := newTestState(t)

	// Ingest two documents sharing the same term so both would match a query.
	keep, err := ingest.Accept(state, "kept doc", "golang search engine")
	if err != nil {
		t.Fatalf("ingest keep: %v", err)
	}
	gone, err := ingest.Accept(state, "deleted doc", "golang search engine")
	if err != nil {
		t.Fatalf("ingest gone: %v", err)
	}
	if _, err := refresh.Flush(state); err != nil {
		t.Fatalf("refresh: %v", err)
	}

	// Sanity check: both documents are reachable before the delete.
	before := Search(state, "golang", 10)
	if !containsDoc(before, gone.ID) || !containsDoc(before, keep.ID) {
		t.Fatalf("expected both docs before delete, got %v", before)
	}

	// Delete one document: this writes the tombstone.
	if err := tombstone.Delete(state, gone.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}

	after := Search(state, "golang", 10)
	if containsDoc(after, gone.ID) {
		t.Fatalf("deleted document %q still appears in results: %v", gone.ID, after)
	}
	if !containsDoc(after, keep.ID) {
		t.Fatalf("non-deleted document %q dropped from results: %v", keep.ID, after)
	}

	// MultiSearch must inherit the same filtering.
	multi := MultiSearch(state, []string{"golang", "search"}, 10)
	if containsDoc(multi, gone.ID) {
		t.Fatalf("deleted document %q still appears in multi results: %v", gone.ID, multi)
	}
}

func containsDoc(results []Result, docID string) bool {
	for _, r := range results {
		if r.DocID == docID {
			return true
		}
	}
	return false
}
