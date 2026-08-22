package query

import (
	"docindex/internal/store"
)

// Snapshot is the segment set a query reads from.
type Snapshot struct {
	SegmentIDs []string `json:"segment_ids"`
}

// Capture snapshots the currently visible segment set.
func Capture(state *store.State) Snapshot {
	var ids []string
	for _, seg := range state.VisibleSegments() {
		ids = append(ids, seg.ID)
	}
	return Snapshot{SegmentIDs: ids}
}

// Referenced reports whether a segment is part of the snapshot.
func (s Snapshot) Referenced(segID string) bool {
	for _, id := range s.SegmentIDs {
		if id == segID {
			return true
		}
	}
	return false
}
