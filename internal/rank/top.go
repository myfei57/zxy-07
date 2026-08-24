package rank

import (
	"sort"

	"docindex/internal/store"
)

// TopTerm is one entry of the top-terms overview.
type TopTerm struct {
	Term      string `json:"term"`
	DocFreq   int    `json:"doc_freq"`
	TotalFreq int    `json:"total_freq"`
}

// TopTerms returns the terms with the highest total frequency, used by the
// console overview to show the index vocabulary distribution.
func TopTerms(state *store.State, limit int) []TopTerm {
	stats := state.Stats()
	out := make([]TopTerm, 0, len(stats))
	for term, st := range stats {
		out = append(out, TopTerm{
			Term:      term,
			DocFreq:   st.DocFreq,
			TotalFreq: st.TotalFreq,
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].TotalFreq != out[j].TotalFreq {
			return out[i].TotalFreq > out[j].TotalFreq
		}
		return out[i].Term < out[j].Term
	})
	if limit <= 0 || len(out) < limit {
		limit = len(out)
	}
	return out[:limit]
}

// Count returns the number of distinct terms in the vocabulary.
func Count(state *store.State) int {
	return len(state.Stats())
}
