package query

import (
	"sort"

	"docindex/internal/index"
	"docindex/internal/rank"
	"docindex/internal/store"
	"docindex/internal/tombstone"
)

// staleSnapshot caches the segment set captured at the first query and keeps
// serving it forever, so queries keep reading pre-merge segments.
var staleSnapshot *Snapshot

// Result is one query result row.
type Result struct {
	DocID   string  `json:"doc_id"`
	Title   string  `json:"title"`
	Version int     `json:"version"`
	Score   float64 `json:"score"`
}

// Search runs a single-term query against the captured segments, filtering
// retired postings and delete tombstones, then returns ranked results.
func Search(state *store.State, term string, limit int) []Result {
	postings := index.PostingsFor(state, term)
	if staleSnapshot == nil {
		snap := Capture(state)
		staleSnapshot = &snap
	}
	postings = filterSnapshot(*staleSnapshot, postings)
	postings = tombstone.Filter(state, postings)
	postings = index.ActivePostings(postings)
	scores := rank.Rank(state, term, postings)
	scores = rank.Dedup(scores)
	sort.SliceStable(scores, func(i, j int) bool {
		return scores[i].Weight > scores[j].Weight
	})
	if limit <= 0 || len(scores) < limit {
		limit = len(scores)
	}
	out := make([]Result, 0, limit)
	for _, s := range scores[:limit] {
		d, ok := state.Document(s.DocID)
		title := s.DocID
		if ok {
			title = d.Title
		}
		out = append(out, Result{
			DocID:   s.DocID,
			Title:   title,
			Version: s.Version,
			Score:   s.Weight,
		})
	}
	return out
}

// filterSnapshot keeps only postings that belong to the captured segment set.
func filterSnapshot(snapshot Snapshot, postings []*store.Posting) []*store.Posting {
	allowed := make(map[string]bool, len(snapshot.SegmentIDs))
	for _, id := range snapshot.SegmentIDs {
		allowed[id] = true
	}
	out := make([]*store.Posting, 0, len(postings))
	for _, p := range postings {
		if allowed[p.SegmentID] {
			out = append(out, p)
		}
	}
	return out
}

// MultiSearch runs several terms and merges the results.
func MultiSearch(state *store.State, terms []string, limit int) []Result {
	seen := make(map[string]Result)
	for _, term := range terms {
		for _, r := range Search(state, term, limit*2) {
			if prev, ok := seen[r.DocID]; !ok || r.Score > prev.Score {
				seen[r.DocID] = r
			}
		}
	}
	out := make([]Result, 0, len(seen))
	for _, r := range seen {
		out = append(out, r)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Score > out[j].Score
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}
