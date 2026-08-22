package console

import (
	"net/http"
	"strings"

	"docindex/internal/query"
)

func (a *API) Search(w http.ResponseWriter, r *http.Request) {
	term := r.URL.Query().Get("q")
	if term == "" {
		writeErr(w, http.StatusBadRequest, errBadBody)
		return
	}
	results := query.Search(a.state, term, 50)
	hints := query.Suggest(a.state, term, 5)
	writeJSON(w, http.StatusOK, map[string]any{
		"term":    term,
		"results": results,
		"suggest": hints,
	})
}

func (a *API) MultiSearch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if q == "" {
		writeErr(w, http.StatusBadRequest, errBadBody)
		return
	}
	terms := strings.Fields(strings.ToLower(q))
	results := query.MultiSearch(a.state, terms, 50)
	writeJSON(w, http.StatusOK, map[string]any{
		"terms":   terms,
		"results": results,
	})
}

func (a *API) Stats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.state.Summarize())
}

func (a *API) Suggest(w http.ResponseWriter, r *http.Request) {
	prefix := r.URL.Query().Get("q")
	if prefix == "" {
		writeErr(w, http.StatusBadRequest, errBadBody)
		return
	}
	hints := query.Suggest(a.state, prefix, 10)
	writeJSON(w, http.StatusOK, map[string]any{
		"prefix": prefix,
		"terms":  hints,
	})
}

func (a *API) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"docs":    len(a.state.Documents()),
		"segments": len(a.state.Segments()),
	})
}

func (a *API) ListAudit(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.state.RecentAudit(100))
}

func (a *API) GetAuditEntry(w http.ResponseWriter, r *http.Request) {
	id := chiURL(r, "id")
	for _, e := range a.state.AuditEntries() {
		if e.ID == id {
			writeJSON(w, http.StatusOK, e)
			return
		}
	}
	writeErr(w, http.StatusNotFound, errNotFound)
}
