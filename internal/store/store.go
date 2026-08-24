package store

import (
	"path/filepath"
	"sort"
	"sync"
)

// State is the central in-memory plus file-backed registry.
type State struct {
	mu        sync.RWMutex
	root      string
	docs      map[string]*Document
	segments  map[string]*Segment
	postings  map[string][]*Posting
	tombstones map[string]*Tombstone
	stats     map[string]*TermStats
	cursor    *RefreshCursor
	quota     *QuotaState
	audit     map[string]*AuditEntry
}

// NewState creates a State rooted at dir.
func NewState(dir string) *State {
	return &State{
		root:       dir,
		docs:       make(map[string]*Document),
		segments:   make(map[string]*Segment),
		postings:   make(map[string][]*Posting),
		tombstones: make(map[string]*Tombstone),
		stats:      make(map[string]*TermStats),
		cursor:     &RefreshCursor{},
		quota:      &QuotaState{LimitBytes: 1 << 20},
		audit:      make(map[string]*AuditEntry),
	}
}

// Root returns the state root directory.
func (s *State) Root() string {
	return s.root
}

func sortedKeys[T any](m map[string]T) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func (s *State) PutDocument(d *Document) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.docs[d.ID] = d
	return SaveJSON(filepath.Join(s.root, "docs", d.ID+".json"), d)
}

func (s *State) Document(id string) (*Document, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.docs[id]
	return d, ok
}

func (s *State) Documents() []*Document {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Document, 0, len(s.docs))
	for _, k := range sortedKeys(s.docs) {
		out = append(out, s.docs[k])
	}
	return out
}

func (s *State) PutSegment(seg *Segment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.segments[seg.ID] = seg
	return SaveJSON(filepath.Join(s.root, "segments", seg.ID+".json"), seg)
}

// RemoveSegment deletes a segment from the registry.
func (s *State) RemoveSegment(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.segments, id)
	return nil
}

func (s *State) Segment(id string) (*Segment, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	seg, ok := s.segments[id]
	return seg, ok
}

func (s *State) Segments() []*Segment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Segment, 0, len(s.segments))
	for _, k := range sortedKeys(s.segments) {
		out = append(out, s.segments[k])
	}
	return out
}

func (s *State) PutPostings(term string, postings []*Posting) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.postings[term] = append(s.postings[term], postings...)
	return nil
}

func (s *State) Postings(term string) []*Posting {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]*Posting(nil), s.postings[term]...)
}

// ReplacePostings overwrites the posting list of one term.
func (s *State) ReplacePostings(term string, postings []*Posting) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.postings[term] = append([]*Posting(nil), postings...)
	return nil
}

// ReplaceAllPostings replaces every term posting list with the given map.
func (s *State) ReplaceAllPostings(merged map[string][]*Posting) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.postings = make(map[string][]*Posting, len(merged))
	for term, list := range merged {
		s.postings[term] = append([]*Posting(nil), list...)
	}
	return nil
}

func (s *State) AllPostings() map[string][]*Posting {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string][]*Posting, len(s.postings))
	for k, v := range s.postings {
		out[k] = append([]*Posting(nil), v...)
	}
	return out
}

func (s *State) PutTombstone(t *Tombstone) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tombstones[t.DocID] = t
	return SaveJSON(filepath.Join(s.root, "tombstones", t.DocID+".json"), t)
}

func (s *State) Tombstone(docID string) (*Tombstone, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.tombstones[docID]
	return t, ok
}

func (s *State) Tombstones() []*Tombstone {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Tombstone, 0, len(s.tombstones))
	for _, k := range sortedKeys(s.tombstones) {
		out = append(out, s.tombstones[k])
	}
	return out
}

func (s *State) PutStats(st *TermStats) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stats[st.Term] = st
	return nil
}

func (s *State) Stats() map[string]*TermStats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]*TermStats, len(s.stats))
	for k, v := range s.stats {
		out[k] = v
	}
	return out
}

func (s *State) PutCursor(c *RefreshCursor) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cursor = c
	return SaveJSON(filepath.Join(s.root, "cursor.json"), c)
}

func (s *State) Cursor() *RefreshCursor {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.cursor == nil {
		return &RefreshCursor{}
	}
	return s.cursor
}

func (s *State) PutQuota(q *QuotaState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.quota = q
	return SaveJSON(filepath.Join(s.root, "quota.json"), q)
}

func (s *State) Quota() *QuotaState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.quota == nil {
		return &QuotaState{LimitBytes: 1 << 20}
	}
	return s.quota
}

func (s *State) PutAudit(e *AuditEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audit[e.ID] = e
	return SaveJSON(filepath.Join(s.root, "audit", e.ID+".json"), e)
}

func (s *State) AuditEntries() []*AuditEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*AuditEntry, 0, len(s.audit))
	for _, k := range sortedKeys(s.audit) {
		out = append(out, s.audit[k])
	}
	return out
}

func (s *State) RecentAudit(limit int) []*AuditEntry {
	all := s.AuditEntries()
	if len(all) <= limit {
		return all
	}
	return all[len(all)-limit:]
}
