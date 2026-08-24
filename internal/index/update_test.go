package index

import (
	"testing"

	"docindex/internal/doc"
	"docindex/internal/segment"
	"docindex/internal/store"
	"docindex/internal/token"
)

// TestUpdateLeavesSingleVisibleVersion asserts that after updating a document
// the old version's postings are retired and only the new version stays
// active, so the same document is never visible twice under one term.
func TestUpdateLeavesSingleVisibleVersion(t *testing.T) {
	dir := t.TempDir()
	state := store.NewState(dir)

	// Seed: one document at version 1 carrying "alpha" twice.
	d, err := doc.Register(state, "title one", "alpha alpha")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	seg, err := segment.Open(state)
	if err != nil {
		t.Fatalf("open segment: %v", err)
	}
	if err := Append(state, seg.ID, BuildPostings(d.ID, d.Version, token.Counts("alpha alpha"))); err != nil {
		t.Fatalf("append: %v", err)
	}

	// Update so "alpha" now appears once (down from twice).
	if _, err := Update(state, d.ID, "title two", "alpha"); err != nil {
		t.Fatalf("update: %v", err)
	}

	// The "alpha" posting list must hold exactly one active entry for this
	// document, carrying the new version number (2).
	list := PostingsFor(state, "alpha")
	var active []*store.Posting
	for _, p := range list {
		if p.DocID == d.ID && !p.Retired {
			active = append(active, p)
		}
	}
	if len(active) != 1 {
		t.Fatalf("expected exactly one active posting for %s, got %d: %+v", d.ID, len(active), active)
	}
	if active[0].Version != 2 {
		t.Fatalf("active posting version = %d, want 2", active[0].Version)
	}
	if active[0].Count != 1 {
		t.Fatalf("active posting count = %d, want 1 (new version)", active[0].Count)
	}

	// Every superseded posting for this document must be retired.
	for _, p := range list {
		if p.DocID == d.ID && p.Version < 2 && !p.Retired {
			t.Fatalf("old version posting not retired: %+v", p)
		}
	}

	// The registry must reflect the new content and version after the single
	// durable write, so a restart never reads a new version with old content.
	got, ok := state.Document(d.ID)
	if !ok {
		t.Fatalf("document gone")
	}
	if got.Version != 2 {
		t.Fatalf("registry version = %d, want 2", got.Version)
	}
	if got.Title != "title two" || got.Body != "alpha" {
		t.Fatalf("registry content = %q/%q, want %q/%q", got.Title, got.Body, "title two", "alpha")
	}
}

// TestRetireBeforeKeepsNewVersion verifies the version-scoped retire helper
// only retires postings strictly below beforeVersion, leaving the new
// version's postings active. This is the guard that lets Update append the
// new version before retiring the old one without hiding both.
func TestRetireBeforeKeepsNewVersion(t *testing.T) {
	dir := t.TempDir()
	state := store.NewState(dir)

	// Two postings for the same document/term: version 1 and version 2.
	seg, err := segment.Open(state)
	if err != nil {
		t.Fatalf("open segment: %v", err)
	}
	if err := Append(state, seg.ID, []*store.Posting{
		{Term: "alpha", DocID: "d1", Version: 1, Count: 2},
		{Term: "alpha", DocID: "d1", Version: 2, Count: 1},
	}); err != nil {
		t.Fatalf("append: %v", err)
	}

	if err := RetireBefore(state, "d1", 2); err != nil {
		t.Fatalf("retirebefore: %v", err)
	}

	list := PostingsFor(state, "alpha")
	active := 0
	retired := 0
	for _, p := range list {
		if p.DocID != "d1" {
			continue
		}
		if p.Version == 1 {
			if p.Retired {
				retired++
			} else {
				t.Fatalf("version 1 should be retired, got %+v", p)
			}
		}
		if p.Version == 2 {
			if p.Retired {
				t.Fatalf("version 2 must stay active, got retired")
			}
			active++
		}
	}
	if retired != 1 {
		t.Fatalf("retired v1 count = %d, want 1", retired)
	}
	if active != 1 {
		t.Fatalf("active v2 count = %d, want 1", active)
	}
}
