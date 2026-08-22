package merge

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"docindex/internal/rank"
	"docindex/internal/segment"
	"docindex/internal/store"
	"docindex/internal/tombstone"
)

var ErrEmptyPlan = errors.New("merge plan is empty")

// Execute merges the selected sealed segments into one new visible segment.
// Tombstones are carried into the merged postings so deleted documents never
// reappear, and the ranking statistics are refreshed from the merged set.
func Execute(state *store.State, segIDs []string) (*store.Segment, error) {
	if len(segIDs) == 0 {
		return nil, ErrEmptyPlan
	}
	selected := make(map[string]bool, len(segIDs))
	for _, id := range segIDs {
		seg, ok := segment.ByID(state, id)
		if !ok || !segment.IsSealed(seg) {
			return nil, segment.ErrNotSealed
		}
		selected[id] = true
	}

	// Collect postings that belong to the selected segments.
	merged := make(map[string][]*store.Posting)
	kept := make(map[string][]*store.Posting)
	for term, list := range state.AllPostings() {
		for _, p := range list {
			if selected[p.SegmentID] {
				merged[term] = append(merged[term], p)
			} else {
				kept[term] = append(kept[term], p)
			}
		}
	}
	merged = tombstone.Carry(state, merged)

	newSeg := &store.Segment{
		ID:        uuid.NewString(),
		State:     store.SegmentSealed,
		CreatedAt: time.Now().UTC(),
		SealedAt:  time.Now().UTC(),
		File:      "seg-" + uuid.NewString() + ".json",
		Visible:   true,
	}
	if err := state.PutSegment(newSeg); err != nil {
		return nil, err
	}
	// Tag the merged postings with the new segment and preserve the postings
	// of every non-selected segment (e.g. the open segment).
	for term, list := range merged {
		tagged := make([]*store.Posting, 0, len(list))
		for _, p := range list {
			cp := *p
			cp.SegmentID = newSeg.ID
			tagged = append(tagged, &cp)
		}
		kept[term] = append(kept[term], tagged...)
	}
	if err := state.ReplaceAllPostings(kept); err != nil {
		return nil, err
	}
	for _, id := range segIDs {
		seg, _ := segment.ByID(state, id)
		if err := segment.MarkMerged(state, seg); err != nil {
			return nil, err
		}
		if err := segment.MarkObsolete(state, seg); err != nil {
			return nil, err
		}
	}
	if err := rank.Refresh(state); err != nil {
		return nil, err
	}
	return newSeg, nil
}
