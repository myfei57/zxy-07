package console

import (
	"docindex/internal/segment"
	"docindex/internal/store"
)

// sealSegments seals all open segments and returns how many were sealed.
func sealSegments(state *store.State) (int, error) {
	count := 0
	for _, seg := range state.Segments() {
		if seg.State != store.SegmentOpen {
			continue
		}
		if err := segment.Seal(state, seg); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}
