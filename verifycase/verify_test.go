package verifycase

import (
	"testing"

	"docindex/internal/ingest"
	"docindex/internal/index"
	"docindex/internal/refresh"
	"docindex/internal/store"
)

func TestUpdateRetiresOldVersionBeforeVisible(t *testing.T) {
	state := store.NewState(t.TempDir())
	d, err := ingest.Accept(state, "Manual", "gateway config guide")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := refresh.Flush(state); err != nil {
		t.Fatal(err)
	}
	if _, err := index.Update(state, d.ID, "Manual v2", "gateway config guide updated"); err != nil {
		t.Fatal(err)
	}
	if _, err := refresh.Flush(state); err != nil {
		t.Fatal(err)
	}
	active := 0
	for _, p := range state.Postings("gateway") {
		if p.DocID != d.ID || p.Retired {
			continue
		}
		active++
	}
	if active != 1 {
		t.Fatalf("expected exactly one active posting per term after update, got %d", active)
	}
}
