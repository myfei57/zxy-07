package verifycase

import (
	"os"
	"path/filepath"
	"testing"

	"docindex/internal/ingest"
	"docindex/internal/refresh"
	"docindex/internal/segment"
	"docindex/internal/store"
)

func TestRefreshWaitsForSegmentDurable(t *testing.T) {
	dir := t.TempDir()
	state := store.NewState(dir)
	if _, err := ingest.Accept(state, "Manual", "gateway config guide"); err != nil {
		t.Fatal(err)
	}
	seg, err := segment.SealOpen(state)
	if err != nil {
		t.Fatal(err)
	}
	// Block the segment file write so commit must fail.
	if err := os.MkdirAll(filepath.Join(dir, "segments", seg.File), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := refresh.Advance(state); err == nil {
		t.Fatal("expected the segment commit to fail")
	}
	after, ok := state.Segment(seg.ID)
	if !ok {
		t.Fatal("segment missing")
	}
	if after.Visible {
		t.Fatal("segment became visible although its file was not durable")
	}
}
