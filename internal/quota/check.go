package quota

import (
	"errors"

	"docindex/internal/store"
)

var ErrExceeded = errors.New("quota exceeded")

// Check verifies that adding size bytes stays within the limit.
func Check(state *store.State, size int64) error {
	q := state.Quota()
	if q.UsedBytes+size > q.LimitBytes {
		return ErrExceeded
	}
	return nil
}

// Reserve adds size bytes to the used quota.
func Reserve(state *store.State, size int64) error {
	q := state.Quota()
	cp := *q
	cp.UsedBytes += size
	return state.PutQuota(&cp)
}
