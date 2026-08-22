package verifycase

import (
	"testing"

	"docindex/internal/ingest"
	"docindex/internal/merge"
	"docindex/internal/query"
	"docindex/internal/refresh"
	"docindex/internal/segment"
	"docindex/internal/store"
)

func TestQueryUsesCurrentSegmentsAfterMerge(t *testing.T) {
	state := store.NewState(t.TempDir())
	if _, err := ingest.Accept(state, "One", "alpha beta"); err != nil {
		t.Fatal(err)
	}
	seg1, err := segment.SealOpen(state)
	if err != nil {
		t.Fatal(err)
	}
	if err := refresh.Advance(state); err != nil {
		t.Fatal(err)
	}
	// First query captures the pre-merge segment snapshot.
	if len(query.Search(state, "alpha", 10)) != 1 {
		t.Fatal("expected one hit before the merge")
	}
	if _, err := ingest.Accept(state, "Two", "gamma delta"); err != nil {
		t.Fatal(err)
	}
	seg2, err := segment.SealOpen(state)
	if err != nil {
		t.Fatal(err)
	}
	if err := refresh.Advance(state); err != nil {
		t.Fatal(err)
	}
	if _, err := merge.Execute(state, []string{seg1.ID, seg2.ID}); err != nil {
		t.Fatal(err)
	}
	if len(query.Search(state, "delta", 10)) != 1 {
		t.Fatal("query did not read the post-merge segment set")
	}
}
