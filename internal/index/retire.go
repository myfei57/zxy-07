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

// RetireBefore marks every posting of a document whose version is strictly
// less than beforeVersion as retired. Update uses it to retire only the
// previous version after the new version's postings have been appended, so
// the freshly written version stays visible while the superseded one is
// hidden. Filtering by version is what prevents Update from retiring the
// new version it just wrote alongside the old one.
func RetireBefore(state *store.State, docID string, beforeVersion int) error {
	all := state.AllPostings()
	for term, list := range all {
		changed := false
		for _, p := range list {
			if p.DocID == docID && p.Version < beforeVersion && !p.Retired {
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
