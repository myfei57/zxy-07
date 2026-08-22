package rank

import (
	"math"

	"docindex/internal/store"
)

// Score is one ranked hit.
type Score struct {
	DocID   string  `json:"doc_id"`
	Version int     `json:"version"`
	Count   int     `json:"count"`
	Weight  float64 `json:"weight"`
}

// Rank scores the postings of a term using the current term statistics.
func Rank(state *store.State, term string, postings []*store.Posting) []Score {
	stats := state.Stats()
	st := stats[term]
	out := make([]Score, 0, len(postings))
	for _, p := range postings {
		if p.Retired {
			continue
		}
		weight := 1.0
		if st != nil && st.DocFreq > 0 {
			idf := math.Log2(1 + float64(st.TotalFreq)/float64(st.DocFreq))
			weight = float64(p.Count) * idf
		} else {
			weight = float64(p.Count)
		}
		out = append(out, Score{
			DocID:   p.DocID,
			Version: p.Version,
			Count:   p.Count,
			Weight:  weight,
		})
	}
	return out
}

// Dedup keeps the highest-scoring hit per document.
func Dedup(scores []Score) []Score {
	best := make(map[string]Score)
	for _, s := range scores {
		if prev, ok := best[s.DocID]; !ok || s.Weight > prev.Weight {
			best[s.DocID] = s
		}
	}
	out := make([]Score, 0, len(best))
	for _, s := range best {
		out = append(out, s)
	}
	return out
}
