package segment

import (
	"os"
	"path/filepath"
	"testing"

	"docindex/internal/store"
)

// TestCommitVisibleOnlyAfterDurableWrite asserts the core visibility contract:
// a segment becomes query-visible only after its file has landed on disk.
// Regressions that flip Visible before SaveJSON re-expose the half-written-segment
// bug where queries could read a segment whose file had not finished flushing.
func TestCommitVisibleOnlyAfterDurableWrite(t *testing.T) {
	dir := t.TempDir()
	state := store.NewState(dir)

	seg, err := New(state)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := Seal(state, seg); err != nil {
		t.Fatalf("Seal: %v", err)
	}

	// Before commit: sealed, not visible, no file on disk yet.
	if seg.Visible {
		t.Fatal("segment visible before commit")
	}
	if _, err := os.Stat(filepath.Join(dir, "segments", seg.File)); !os.IsNotExist(err) {
		t.Fatalf("segment file should not exist before commit, got err=%v", err)
	}

	if err := Commit(state, seg); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	// After commit: visible AND the file is durably present.
	if !seg.Visible {
		t.Fatal("segment not visible after commit")
	}
	if _, err := os.Stat(filepath.Join(dir, "segments", seg.File)); err != nil {
		t.Fatalf("segment file should exist after commit, got err=%v", err)
	}
	visible := state.VisibleSegments()
	if len(visible) != 1 || visible[0].ID != seg.ID {
		t.Fatalf("expected 1 visible segment %s, got %+v", seg.ID, visible)
	}
}

// TestCommitFailureLeavesSegmentInvisible asserts that when the durable write
// fails, the segment stays sealed-but-invisible: queries must never see a
// segment whose file failed to land.
func TestCommitFailureLeavesSegmentInvisible(t *testing.T) {
	dir := t.TempDir()
	state := store.NewState(dir)

	seg, err := New(state)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := Seal(state, seg); err != nil {
		t.Fatalf("Seal: %v", err)
	}

	// Force the durable write to fail without disturbing the already-existing
	// segments directory: a NUL byte in the filename is rejected by every
	// platform's file syscall, while MkdirAll on the existing parent is a no-op.
	seg.File = "seg-\x00invalid.json"

	err = Commit(state, seg)
	if err == nil {
		t.Fatal("expected Commit to fail when the durable write fails")
	}

	// The segment must remain invisible to queries despite the commit attempt.
	if seg.Visible {
		t.Fatal("segment was marked visible despite a failed durable write")
	}
	if got := state.VisibleSegments(); len(got) != 0 {
		t.Fatalf("expected 0 visible segments after failed commit, got %d", len(got))
	}
}
