package verifycase

import (
	"testing"

	"docindex/internal/ingest"
	"docindex/internal/query"
	"docindex/internal/refresh"
	"docindex/internal/store"
	"docindex/internal/tombstone"
)

func TestQueryFiltersDeletedDocuments(t *testing.T) {
	state := store.NewState(t.TempDir())
	d, err := ingest.Accept(state, "Manual", "gateway config guide")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := refresh.Flush(state); err != nil {
		t.Fatal(err)
	}
	if len(query.Search(state, "gateway", 10)) != 1 {
		t.Fatal("expected one hit before delete")
	}
	if err := tombstone.Delete(state, d.ID); err != nil {
		t.Fatal(err)
	}
	if len(query.Search(state, "gateway", 10)) != 0 {
		t.Fatal("deleted document still returned by query")
	}
}
