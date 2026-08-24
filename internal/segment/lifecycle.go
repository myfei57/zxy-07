package segment

import (
	"errors"
	"time"

	"docindex/internal/store"
)

var (
	ErrNotOpen   = errors.New("segment is not open")
	ErrNotSealed = errors.New("segment is not sealed")
	ErrObsolete  = errors.New("segment is obsolete")
)

// IsOpen reports whether the segment still accepts writes.
func IsOpen(seg *store.Segment) bool {
	return seg != nil && seg.State == store.SegmentOpen
}

// IsSealed reports whether the segment is sealed (mergeable).
func IsSealed(seg *store.Segment) bool {
	return seg != nil && seg.State == store.SegmentSealed
}

// Seal freezes an open segment so it stops accepting writes.
func Seal(state *store.State, seg *store.Segment) error {
	if seg == nil {
		return ErrNotOpen
	}
	if !IsOpen(seg) {
		return ErrNotOpen
	}
	seg.State = store.SegmentSealed
	seg.SealedAt = time.Now().UTC()
	return state.PutSegment(seg)
}

// SealOpen freezes whatever the current open segment is.
func SealOpen(state *store.State) (*store.Segment, error) {
	seg, err := Open(state)
	if err != nil {
		return nil, err
	}
	if err := Seal(state, seg); err != nil {
		return nil, err
	}
	return seg, nil
}

// MarkMerged flags a sealed segment as merged.
func MarkMerged(state *store.State, seg *store.Segment) error {
	if seg == nil || seg.State != store.SegmentSealed {
		return ErrNotSealed
	}
	seg.State = store.SegmentMerged
	seg.Visible = false
	return state.PutSegment(seg)
}

// MarkObsolete flags a merged segment for cleanup.
func MarkObsolete(state *store.State, seg *store.Segment) error {
	if seg == nil {
		return ErrObsolete
	}
	if seg.State != store.SegmentMerged {
		return ErrObsolete
	}
	seg.State = store.SegmentObsolete
	seg.Visible = false
	return state.PutSegment(seg)
}

// MarkPurged removes a segment from the active registry.
func MarkPurged(state *store.State, seg *store.Segment) error {
	if seg == nil {
		return ErrObsolete
	}
	return state.RemoveSegment(seg.ID)
}
