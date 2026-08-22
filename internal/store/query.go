package store

// VisibleSegments returns segments that are durably visible to queries.
func (s *State) VisibleSegments() []*Segment {
	var out []*Segment
	for _, seg := range s.Segments() {
		if seg.Visible {
			out = append(out, seg)
		}
	}
	return out
}

// IndexStats is the high-level index statistics snapshot.
type IndexStats struct {
	Documents    int            `json:"documents"`
	ActiveDocs   int            `json:"active_docs"`
	DeletedDocs  int            `json:"deleted_docs"`
	Segments     int            `json:"segments"`
	VisibleSegs  int            `json:"visible_segments"`
	Terms        int            `json:"terms"`
	UsedBytes    int64          `json:"used_bytes"`
	LimitBytes   int64          `json:"limit_bytes"`
	Cursor       string         `json:"cursor_segment"`
}

// Summarize builds an IndexStats snapshot from the state.
func (s *State) Summarize() IndexStats {
	docs := s.Documents()
	segs := s.Segments()
	stats := s.Stats()
	quota := s.Quota()
	cursor := s.Cursor()
	var deleted int
	for _, d := range docs {
		if d.Status == DocDeleted || d.Status == DocPurged {
			deleted++
		}
	}
	return IndexStats{
		Documents:   len(docs),
		ActiveDocs:  len(docs) - deleted,
		DeletedDocs: deleted,
		Segments:    len(segs),
		VisibleSegs: len(s.VisibleSegments()),
		Terms:       len(stats),
		UsedBytes:   quota.UsedBytes,
		LimitBytes:  quota.LimitBytes,
		Cursor:      cursor.SegmentID,
	}
}
