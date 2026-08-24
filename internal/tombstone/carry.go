package tombstone

import (
	"docindex/internal/store"
)

// Carry applies the tombstone registry onto a posting map produced by a merge.
// Merged segments must never resurrect deleted documents.
func Carry(state *store.State, postings map[string][]*store.Posting) map[string][]*store.Posting {
	deleted := Deleted(state)
	out := make(map[string][]*store.Posting, len(postings))
	for term, list := range postings {
		kept := make([]*store.Posting, 0, len(list))
		for _, p := range list {
			if deleted[p.DocID] || p.Retired {
				continue
			}
			kept = append(kept, p)
		}
		if len(kept) > 0 {
			out[term] = kept
		}
	}
	return out
}
