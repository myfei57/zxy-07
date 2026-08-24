package segment

import (
	"errors"
	"path/filepath"
	"time"

	"docindex/internal/store"
)

var ErrCommitFailed = errors.New("segment commit failed")

// Commit durably persists the segment file and marks the segment visible.
// The segment file is written durably before Visible flips, so a failed flush
// never exposes a half-written segment to queries: a write failure returns early
// with the segment still sealed-but-invisible, and only a fully landed file is
// ever published to the query-visible registry.
func Commit(state *store.State, seg *store.Segment) error {
	if seg == nil {
		return ErrCommitFailed
	}
	if seg.State != store.SegmentSealed {
		return ErrNotSealed
	}
	path := filepath.Join(state.Root(), "segments", seg.File)
	if err := store.SaveJSON(path, seg); err != nil {
		return ErrCommitFailed
	}
	seg.Visible = true
	seg.SealedAt = time.Now().UTC()
	return state.PutSegment(seg)
}

// CommitAll seals and commits the current open segment so its postings become
// query-visible. It is a no-op when no open segment exists.
func CommitAll(state *store.State) (*store.Segment, error) {
	seg, err := Open(state)
	if err != nil {
		return nil, err
	}
	if !IsOpen(seg) {
		return seg, nil
	}
	if err := Seal(state, seg); err != nil {
		return nil, err
	}
	if err := Commit(state, seg); err != nil {
		return nil, err
	}
	return seg, nil
}

// IsVisible reports whether a segment is query-visible.
func IsVisible(seg *store.Segment) bool {
	return seg != nil && seg.Visible
}
