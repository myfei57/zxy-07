package audit

import (
	"time"

	"github.com/google/uuid"

	"docindex/internal/store"
)

// Record appends one audit entry.
func Record(state *store.State, action, target, detail string) error {
	e := &store.AuditEntry{
		ID:     uuid.NewString(),
		Action: action,
		Target: target,
		Detail: detail,
		At:     time.Now().UTC(),
	}
	return state.PutAudit(e)
}
