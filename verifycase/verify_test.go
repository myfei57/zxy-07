package verifycase

import (
	"testing"

	"docindex/internal/ingest"
	"docindex/internal/merge"
	"docindex/internal/query"
	"docindex/internal/refresh"
	"docindex/internal/retention"
	"docindex/internal/segment"
	"docindex/internal/store"
)

func TestRetentionKeepsReferencedSegments(t *testing.T) {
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
	// Capture a snapshot that references both segments, then merge them away.
	snap := query.Capture(state)
	if _, err := merge.Execute(state, []string{seg1.ID, seg2.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := retention.PurgeAll(state, []query.Snapshot{snap}); err != nil {
		t.Fatal(err)
	}
	if _, ok := state.Segment(seg1.ID); !ok {
		t.Fatal("referenced segment was purged by retention")
	}
	if _, ok := state.Segment(seg2.ID); !ok {
		t.Fatal("referenced segment was purged by retention")
	}
}
