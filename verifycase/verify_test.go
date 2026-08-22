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

func TestCursorAdvancesAfterCommitDurable(t *testing.T) {
	dir := t.TempDir()
	state := store.NewState(dir)
	if _, err := ingest.Accept(state, "Manual", "gateway config guide"); err != nil {
		t.Fatal(err)
	}
	seg, err := segment.SealOpen(state)
	if err != nil {
		t.Fatal(err)
	}
	// Block the segment commit so the durable write must fail.
	if err := os.MkdirAll(filepath.Join(dir, "segments", seg.File), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := refresh.AdvanceCursor(state, seg.ID); err == nil {
		t.Fatal("expected the cursor advance to fail on a non-durable segment")
	}
	if state.Cursor().SegmentID != "" {
		t.Fatal("cursor advanced although the segment commit was not durable")
	}
}
