package index

import (
	"sort"

	"docindex/internal/store"
)

// BuildPostings converts term counts into posting entries for one document.
func BuildPostings(docID string, version int, counts map[string]int) []*store.Posting {
	terms := make([]string, 0, len(counts))
	for t := range counts {
		terms = append(terms, t)
	}
	sort.Strings(terms)
	out := make([]*store.Posting, 0, len(terms))
	for _, t := range terms {
		out = append(out, &store.Posting{
			Term:    t,
			DocID:   docID,
			Version: version,
			Count:   counts[t],
		})
	}
	return out
}

// Append adds postings for one document into the term posting lists, tagging
// every posting with the owning segment.
func Append(state *store.State, segID string, postings []*store.Posting) error {
	byTerm := make(map[string][]*store.Posting)
	for _, p := range postings {
		cp := *p
		cp.SegmentID = segID
		byTerm[p.Term] = append(byTerm[p.Term], &cp)
	}
	for term, list := range byTerm {
		if err := state.PutPostings(term, list); err != nil {
			return err
		}
	}
	return nil
}

// PostingsFor returns the posting list of one term.
func PostingsFor(state *store.State, term string) []*store.Posting {
	return state.Postings(term)
}
