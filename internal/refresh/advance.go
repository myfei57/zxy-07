package refresh

import (
	"docindex/internal/segment"
	"docindex/internal/store"
)

// Advance commits all sealed segments so their postings become query-visible.
// Visibility is granted only after the segment file is durably written.
func Advance(state *store.State) error {
	for _, seg := range state.Segments() {
		if seg.State == store.SegmentSealed && !seg.Visible {
			if err := segment.Commit(state, seg); err != nil {
				return err
			}
		}
	}
	return nil
}

// Flush seals the open segment and then advances visibility.
func Flush(state *store.State) (*store.Segment, error) {
	seg, err := segment.CommitAll(state)
	if err != nil {
		return nil, err
	}
	if err := Advance(state); err != nil {
		return nil, err
	}
	return seg, nil
}
