package store

import "time"

// State machine constants shared across the search control plane.
const (
	DocPending  = "pending"
	DocIndexed  = "indexed"
	DocUpdated  = "updated"
	DocDeleted  = "deleted"
	DocPurged   = "purged"

	SegmentOpen     = "open"
	SegmentSealed   = "sealed"
	SegmentMerged   = "merged"
	SegmentObsolete = "obsolete"

	QuotaOK   = "ok"
	QuotaFull = "full"
)

// Document is one ingested document with its version and lifecycle state.
type Document struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Status    string    `json:"status"`
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Segment is one inverted-index segment with its lifecycle state.
type Segment struct {
	ID        string    `json:"id"`
	State     string    `json:"state"`
	CreatedAt time.Time `json:"created_at"`
	SealedAt  time.Time `json:"sealed_at"`
	Visible   bool      `json:"visible"`
	File      string    `json:"file"`
}

// Posting is one inverted-index entry: a term mapped to a document hit.
type Posting struct {
	Term      string `json:"term"`
	DocID     string `json:"doc_id"`
	Version   int    `json:"version"`
	Count     int    `json:"count"`
	Retired   bool   `json:"retired"`
	SegmentID string `json:"segment_id"`
}

// Tombstone records a deleted document.
type Tombstone struct {
	DocID     string    `json:"doc_id"`
	DeletedAt time.Time `json:"deleted_at"`
}

// TermStats holds term-frequency statistics used for relevance ranking.
type TermStats struct {
	Term      string `json:"term"`
	DocFreq   int    `json:"doc_freq"`
	TotalFreq int    `json:"total_freq"`
}

// RefreshCursor is the durable refresh watermark.
type RefreshCursor struct {
	SegmentID string    `json:"segment_id"`
	Committed time.Time `json:"committed"`
}

// QuotaState is the capacity bookkeeping of one index namespace.
type QuotaState struct {
	UsedBytes int64 `json:"used_bytes"`
	LimitBytes int64 `json:"limit_bytes"`
}

// AuditEntry records one control-plane operation.
type AuditEntry struct {
	ID     string    `json:"id"`
	Action string    `json:"action"`
	Target string    `json:"target"`
	Detail string    `json:"detail"`
	At     time.Time `json:"at"`
}
