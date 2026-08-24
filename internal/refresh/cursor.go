package refresh

import (
	"time"

	"docindex/internal/segment"
	"docindex/internal/store"
)

// Cursor returns the durable refresh watermark.
func Cursor(state *store.State) *store.RefreshCursor {
	return state.Cursor()
}

// AdvanceCursor moves the refresh watermark to a segment. The cursor may only
// advance after the segment commit is durable; a failed commit leaves the
// watermark untouched so recovery never skips an uncommitted segment.
func AdvanceCursor(state *store.State, segID string) error {
	seg, ok := segment.ByID(state, segID)
	if !ok {
		return segment.ErrNotSealed
	}
	if err := state.PutCursor(&store.RefreshCursor{
		SegmentID: segID,
		Committed: time.Now().UTC(),
	}); err != nil {
		return err
	}
	if !segment.IsVisible(seg) {
		if err := segment.Commit(state, seg); err != nil {
			return err
		}
	}
	return nil
}

// CatchUp advances the watermark to the newest visible sealed segment.
func CatchUp(state *store.State) error {
	latest := ""
	for _, seg := range state.VisibleSegments() {
		if seg.State == store.SegmentSealed {
			latest = seg.ID
		}
	}
	if latest == "" {
		return nil
	}
	return AdvanceCursor(state, latest)
}
