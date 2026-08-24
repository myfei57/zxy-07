package segment

import (
	"time"

	"github.com/google/uuid"

	"docindex/internal/store"
)

// New creates a new open segment.
func New(state *store.State) (*store.Segment, error) {
	seg := &store.Segment{
		ID:        uuid.NewString(),
		State:     store.SegmentOpen,
		CreatedAt: time.Now().UTC(),
		File:      "seg-" + uuid.NewString() + ".json",
	}
	if err := state.PutSegment(seg); err != nil {
		return nil, err
	}
	return seg, nil
}

// Open returns the current open segment, creating one if needed.
func Open(state *store.State) (*store.Segment, error) {
	for _, seg := range state.Segments() {
		if seg.State == store.SegmentOpen {
			return seg, nil
		}
	}
	return New(state)
}

// ByID returns a segment or nil.
func ByID(state *store.State, id string) (*store.Segment, bool) {
	return state.Segment(id)
}
