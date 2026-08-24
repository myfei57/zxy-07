package console

import (
	"net/http"

	"docindex/internal/audit"
	"docindex/internal/merge"
	"docindex/internal/quota"
	"docindex/internal/query"
	"docindex/internal/rank"
	"docindex/internal/retention"
	"docindex/internal/store"
)

func (a *API) ListSegments(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.state.Segments())
}

func (a *API) GetSegment(w http.ResponseWriter, r *http.Request) {
	id := chiURL(r, "id")
	s, ok := a.state.Segment(id)
	if !ok {
		writeErr(w, http.StatusNotFound, errNotFound)
		return
	}
	writeJSON(w, http.StatusOK, s)
}

func (a *API) MergeNow(w http.ResponseWriter, r *http.Request) {
	candidates := merge.PlanCandidates(a.state)
	seg, err := merge.Execute(a.state, candidates)
	if err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	_ = audit.Record(a.state, "merge", seg.ID, itoa(len(candidates))+" segments")
	writeJSON(w, http.StatusOK, map[string]any{"merged": seg, "from": candidates})
}

func (a *API) RetentionSweep(w http.ResponseWriter, r *http.Request) {
	snap := query.Capture(a.state)
	purged, err := retention.PurgeAll(a.state, []query.Snapshot{snap})
	if err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	_ = audit.Record(a.state, "retention", "sweep", itoa(purged)+" segments")
	writeJSON(w, http.StatusOK, map[string]any{"purged": purged})
}

func (a *API) RankStats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.state.Stats())
}

func (a *API) TopTerms(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"count": rank.Count(a.state),
		"terms": rank.TopTerms(a.state, 50),
	})
}

func (a *API) GetQuota(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.state.Quota())
}

func (a *API) SetQuota(w http.ResponseWriter, r *http.Request) {
	var body struct {
		LimitBytes int64 `json:"limit_bytes"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, errBadBody)
		return
	}
	if err := setQuotaLimit(a.state, body.LimitBytes); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, a.state.Quota())
}

func setQuotaLimit(state *store.State, limit int64) error {
	return quota.SetLimit(state, limit)
}
