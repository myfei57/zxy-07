package query

import (
	"sort"
	"strings"

	"docindex/internal/store"
)

// Suggest returns the top terms matching a prefix, ranked by total frequency.
// It is used by the query console for autocomplete hints.
func Suggest(state *store.State, prefix string, limit int) []string {
	prefix = strings.ToLower(strings.TrimSpace(prefix))
	if prefix == "" {
		return nil
	}
	stats := state.Stats()
	type candidate struct {
		term string
		freq int
	}
	var matches []candidate
	for term, st := range stats {
		if strings.HasPrefix(term, prefix) {
			matches = append(matches, candidate{term: term, freq: st.TotalFreq})
		}
	}
	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].freq != matches[j].freq {
			return matches[i].freq > matches[j].freq
		}
		return matches[i].term < matches[j].term
	})
	if limit <= 0 || len(matches) < limit {
		limit = len(matches)
	}
	out := make([]string, 0, limit)
	for _, m := range matches[:limit] {
		out = append(out, m.term)
	}
	return out
}
