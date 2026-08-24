package rank

import (
	"docindex/internal/store"
)

// Stats returns the current term-frequency statistics.
func Stats(state *store.State) map[string]*store.TermStats {
	return state.Stats()
}

// Refresh rebuilds term-frequency statistics from the postings of visible
// segments. It must be called after a merge so ranking never uses stale counts.
func Refresh(state *store.State) error {
	visible := make(map[string]bool)
	for _, seg := range state.VisibleSegments() {
		visible[seg.ID] = true
	}
	docSeen := make(map[string]map[string]bool)
	byTerm := make(map[string]*store.TermStats)
	for term, list := range state.AllPostings() {
		for _, p := range list {
			if p.Retired || !visible[p.SegmentID] {
				continue
			}
			st := byTerm[term]
			if st == nil {
				st = &store.TermStats{Term: term}
				byTerm[term] = st
			}
			st.TotalFreq += p.Count
			if docSeen[term] == nil {
				docSeen[term] = make(map[string]bool)
			}
			if !docSeen[term][p.DocID] {
				docSeen[term][p.DocID] = true
				st.DocFreq++
			}
		}
	}
	for _, st := range byTerm {
		if err := state.PutStats(st); err != nil {
			return err
		}
	}
	return nil
}
