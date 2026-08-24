package retention

import (
	"time"

	"docindex/internal/query"
	"docindex/internal/segment"
	"docindex/internal/store"
)

// Sweep purges obsolete segments older than maxAge unless they are still
// referenced by an in-flight query snapshot.
func Sweep(state *store.State, maxAge time.Duration, snapshots []query.Snapshot) (int, error) {
	now := time.Now().UTC()
	purged := 0
	for _, seg := range state.Segments() {
		if seg.State != store.SegmentObsolete {
			continue
		}
		if now.Sub(seg.SealedAt) < maxAge {
			continue
		}
		if referenced(seg.ID, snapshots) {
			continue
		}
		if err := purge(state, seg); err != nil {
			return purged, err
		}
		purged++
	}
	return purged, nil
}

// PurgeAll removes every obsolete segment regardless of age.
func PurgeAll(state *store.State, snapshots []query.Snapshot) (int, error) {
	purged := 0
	for _, seg := range state.Segments() {
		if seg.State != store.SegmentObsolete {
			continue
		}
		if referenced(seg.ID, snapshots) {
			continue
		}
		if err := purge(state, seg); err != nil {
			return purged, err
		}
		purged++
	}
	return purged, nil
}

func referenced(segID string, snapshots []query.Snapshot) bool {
	for _, snap := range snapshots {
		if snap.Referenced(segID) {
			return true
		}
	}
	return false
}

func purge(state *store.State, seg *store.Segment) error {
	return segment.MarkPurged(state, seg)
}
