package quota

import "docindex/internal/store"

// SetLimit updates the configured quota limit, preserving used bytes.
func SetLimit(state *store.State, limit int64) error {
	q := state.Quota()
	cp := *q
	cp.LimitBytes = limit
	return state.PutQuota(&cp)
}
