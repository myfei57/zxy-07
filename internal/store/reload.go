package store

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Reload restores the in-memory registries from the durable files on disk.
// It is used at startup so documents, segments, tombstones, the cursor and the
// audit ledger survive a restart.
func Reload(state *State) error {
	if err := reloadDocs(state); err != nil {
		return err
	}
	if err := reloadSegments(state); err != nil {
		return err
	}
	if err := reloadTombstones(state); err != nil {
		return err
	}
	if err := reloadCursor(state); err != nil {
		return err
	}
	if err := reloadQuota(state); err != nil {
		return err
	}
	return reloadAudit(state)
}

func reloadDocs(state *State) error {
	dir := filepath.Join(state.root, "docs")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		var d Document
		if err := LoadJSON(filepath.Join(dir, e.Name()), &d); err != nil {
			return err
		}
		state.docs[d.ID] = &d
	}
	return nil
}

func reloadSegments(state *State) error {
	dir := filepath.Join(state.root, "segments")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		var seg Segment
		if err := LoadJSON(filepath.Join(dir, e.Name()), &seg); err != nil {
			return err
		}
		state.segments[seg.ID] = &seg
	}
	return nil
}

func reloadTombstones(state *State) error {
	dir := filepath.Join(state.root, "tombstones")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		var t Tombstone
		if err := LoadJSON(filepath.Join(dir, e.Name()), &t); err != nil {
			return err
		}
		state.tombstones[t.DocID] = &t
	}
	return nil
}

func reloadCursor(state *State) error {
	path := filepath.Join(state.root, "cursor.json")
	var c RefreshCursor
	if err := LoadJSON(path, &c); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	state.cursor = &c
	return nil
}

func reloadQuota(state *State) error {
	path := filepath.Join(state.root, "quota.json")
	var q QuotaState
	if err := LoadJSON(path, &q); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	state.quota = &q
	return nil
}

func reloadAudit(state *State) error {
	dir := filepath.Join(state.root, "audit")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	ids := make([]string, 0, len(entries))
	byID := make(map[string]*AuditEntry, len(entries))
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		var entry AuditEntry
		if err := LoadJSON(filepath.Join(dir, e.Name()), &entry); err != nil {
			return err
		}
		byID[entry.ID] = &entry
		ids = append(ids, entry.ID)
	}
	sort.Strings(ids)
	for _, id := range ids {
		state.audit[id] = byID[id]
	}
	return nil
}
