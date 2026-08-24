package verifycase

import (
	"strings"
	"testing"

	"docindex/internal/ingest"
	"docindex/internal/quota"
	"docindex/internal/store"
)

func TestQuotaRejectsWriteBeforeAppend(t *testing.T) {
	state := store.NewState(t.TempDir())
	if err := quota.SetLimit(state, 8); err != nil {
		t.Fatal(err)
	}
	body := strings.Repeat("x", 64)
	if _, err := ingest.Accept(state, "Big", body); err == nil {
		t.Fatal("expected the over-quota write to be rejected")
	}
	if len(state.Documents()) != 0 {
		t.Fatal("document was stored although the quota was exceeded")
	}
}
