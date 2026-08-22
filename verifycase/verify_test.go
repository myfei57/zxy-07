package verifycase

import (
	"testing"

	"docindex/internal/ingest"
	"docindex/internal/merge"
	"docindex/internal/segment"
	"docindex/internal/store"
	"docindex/internal/tombstone"
)

func TestMergeKeepsTombstones(t *testing.T) {
	state := store.NewState(t.TempDir())
	d, err := ingest.Accept(state, "Manual", "gateway config guide")
	if err != nil {
		t.Fatal(err)
	}
	if err := tombstone.Delete(state, d.ID); err != nil {
		t.Fatal(err)
	}
	seg, err := segment.SealOpen(state)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := merge.Execute(state, []string{seg.ID}); err != nil {
		t.Fatal(err)
	}
	for _, p := range state.Postings("gateway") {
		if p.DocID == d.ID && !p.Retired {
			t.Fatal("deleted document postings resurrected in the merged segment")
		}
	}
}
