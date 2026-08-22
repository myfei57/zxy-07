package verifycase

import (
	"testing"

	"docindex/internal/ingest"
	"docindex/internal/merge"
	"docindex/internal/segment"
	"docindex/internal/store"
)

func TestMergeExcludesOpenSegment(t *testing.T) {
	state := store.NewState(t.TempDir())
	if _, err := ingest.Accept(state, "One", "alpha beta"); err != nil {
		t.Fatal(err)
	}
	sealed, err := segment.SealOpen(state)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ingest.Accept(state, "Two", "gamma delta"); err != nil {
		t.Fatal(err)
	}
	openSeg, err := segment.Open(state)
	if err != nil {
		t.Fatal(err)
	}
	if openSeg.ID == sealed.ID {
		t.Fatal("open segment unexpectedly equals sealed segment")
	}
	for _, item := range merge.Plan(state) {
		if item.SegmentID == openSeg.ID {
			t.Fatal("merge plan included the open segment that is still receiving writes")
		}
	}
}
