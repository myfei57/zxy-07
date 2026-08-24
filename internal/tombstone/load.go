package tombstone

import (
	"docindex/internal/store"
)

// Deleted returns the set of deleted document IDs.
func Deleted(state *store.State) map[string]bool {
	out := make(map[string]bool)
	for _, t := range state.Tombstones() {
		out[t.DocID] = true
	}
	return out
}

// Filter removes postings whose documents carry a tombstone.
func Filter(state *store.State, postings []*store.Posting) []*store.Posting {
	deleted := Deleted(state)
	out := make([]*store.Posting, 0, len(postings))
	for _, p := range postings {
		if deleted[p.DocID] {
			continue
		}
		out = append(out, p)
	}
	return out
}
