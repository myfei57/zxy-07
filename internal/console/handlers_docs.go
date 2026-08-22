package console

import (
	"encoding/json"
	"net/http"

	"docindex/internal/audit"
	"docindex/internal/doc"
	"docindex/internal/index"
	"docindex/internal/ingest"
	"docindex/internal/refresh"
	"docindex/internal/store"
	"docindex/internal/tombstone"
)

func (a *API) ListDocs(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.state.Documents())
}

func (a *API) GetDoc(w http.ResponseWriter, r *http.Request) {
	id := chiURL(r, "id")
	d, ok := a.state.Document(id)
	if !ok {
		writeErr(w, http.StatusNotFound, errNotFound)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"document": d,
		"active":   doc.IsActive(d),
	})
}

func (a *API) IngestDoc(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, errBadBody)
		return
	}
	d, err := ingest.Accept(a.state, body.Title, body.Body)
	if err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	_ = audit.Record(a.state, "ingest", d.ID, body.Title)
	writeJSON(w, http.StatusCreated, d)
}

func (a *API) IngestBatch(w http.ResponseWriter, r *http.Request) {
	var batch ingest.Batch
	if err := json.NewDecoder(r.Body).Decode(&batch); err != nil {
		writeErr(w, http.StatusBadRequest, errBadBody)
		return
	}
	accepted, skipped, err := ingest.Receive(a.state, batch)
	if err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	_ = audit.Record(a.state, "ingest_batch", "docs", itoa(len(accepted))+" accepted "+itoa(skipped)+" skipped")
	writeJSON(w, http.StatusCreated, map[string]any{
		"accepted": accepted,
		"skipped":  skipped,
	})
}

func (a *API) UpdateDoc(w http.ResponseWriter, r *http.Request) {
	id := chiURL(r, "id")
	var body struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, errBadBody)
		return
	}
	d, err := index.Update(a.state, id, body.Title, body.Body)
	if err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	_ = audit.Record(a.state, "update", id, "v"+itoa(d.Version))
	writeJSON(w, http.StatusOK, d)
}

func (a *API) DeleteDoc(w http.ResponseWriter, r *http.Request) {
	id := chiURL(r, "id")
	if err := tombstone.Delete(a.state, id); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	_ = audit.Record(a.state, "delete", id, "tombstone written")
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (a *API) PurgeDoc(w http.ResponseWriter, r *http.Request) {
	id := chiURL(r, "id")
	if err := doc.Purge(a.state, id); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	_ = audit.Record(a.state, "purge", id, "removed from index")
	writeJSON(w, http.StatusOK, map[string]string{"status": "purged"})
}

func (a *API) RefreshNow(w http.ResponseWriter, r *http.Request) {
	seg, err := refresh.Flush(a.state)
	if err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	_ = audit.Record(a.state, "refresh", seg.ID, "flushed")
	writeJSON(w, http.StatusOK, map[string]any{"segment": seg})
}

func (a *API) SealSegments(w http.ResponseWriter, r *http.Request) {
	sealed, err := sealAll(a.state)
	if err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sealed": sealed})
}

func sealAll(state *store.State) (int, error) {
	return sealSegments(state)
}
