package index

import (
	"docindex/internal/store"
)

// Retire marks every posting of a document as retired across all terms.
// Retired postings are invisible to queries.
func Retire(state *store.State, docID string) error {
	all := state.AllPostings()
	for term, list := range all {
		changed := false
		for _, p := range list {
			if p.DocID == docID && !p.Retired {
				p.Retired = true
				changed = true
			}
		}
		if changed {
			if err := state.ReplacePostings(term, list); err != nil {
				return err
			}
		}
	}
	return nil
}

// ActivePostings filters out retired postings.
func ActivePostings(list []*store.Posting) []*store.Posting {
	out := make([]*store.Posting, 0, len(list))
	for _, p := range list {
		if !p.Retired {
			out = append(out, p)
		}
	}
	return out
}
