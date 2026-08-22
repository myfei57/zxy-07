package verifycase

import (
	"testing"

	"docindex/internal/ingest"
	"docindex/internal/merge"
	"docindex/internal/segment"
	"docindex/internal/store"
)

func TestRankingRefreshesStatsAfterMerge(t *testing.T) {
	state := store.NewState(t.TempDir())
	if _, err := ingest.Accept(state, "One", "alpha alpha"); err != nil {
		t.Fatal(err)
	}
	seg1, err := segment.SealOpen(state)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ingest.Accept(state, "Two", "alpha beta"); err != nil {
		t.Fatal(err)
	}
	seg2, err := segment.SealOpen(state)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := merge.Execute(state, []string{seg1.ID, seg2.ID}); err != nil {
		t.Fatal(err)
	}
	stats := state.Stats()["alpha"]
	if stats == nil {
		t.Fatal("alpha term statistics missing after merge")
	}
	if stats.DocFreq != 2 {
		t.Fatalf("stale term statistics after merge: DocFreq=%d, want 2", stats.DocFreq)
	}
	if stats.TotalFreq != 3 {
		t.Fatalf("stale total frequency after merge: TotalFreq=%d, want 3", stats.TotalFreq)
	}
}
