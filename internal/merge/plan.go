package merge

import (
	"docindex/internal/segment"
	"docindex/internal/store"
)

// PlanItem is one segment selected for a merge.
type PlanItem struct {
	SegmentID string `json:"segment_id"`
	Size      int    `json:"size"`
}

// Plan selects mergeable segments. Only sealed segments may be merged; the
// open segment that is still receiving writes must never enter the plan.
func Plan(state *store.State) []PlanItem {
	var out []PlanItem
	for _, seg := range state.Segments() {
		if seg.State != store.SegmentSealed {
			continue
		}
		if !segment.IsSealed(seg) {
			continue
		}
		out = append(out, PlanItem{
			SegmentID: seg.ID,
			Size:      postingCount(state, seg.ID),
		})
	}
	return out
}

// PlanCandidates returns the segment IDs eligible for merging.
func PlanCandidates(state *store.State) []string {
	plan := Plan(state)
	out := make([]string, 0, len(plan))
	for _, item := range plan {
		out = append(out, item.SegmentID)
	}
	return out
}

func postingCount(state *store.State, segID string) int {
	count := 0
	for _, list := range state.AllPostings() {
		for _, p := range list {
			if p.SegmentID == segID {
				count++
			}
		}
	}
	return count
}
