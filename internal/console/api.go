package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"docindex/internal/store"
)

// API exposes the search control plane over HTTP.
type API struct {
	state *store.State
}

// NewAPI builds the HTTP handler for the search control plane.
func NewAPI(state *store.State) http.Handler {
	api := &API{state: state}
	r := chi.NewRouter()
	r.Get("/", api.IndexPage)
	r.Get("/console/docs", api.DocsPage)
	r.Get("/console/segments", api.SegmentsPage)
	r.Get("/console/search", api.SearchPage)
	r.Get("/console/audit", api.AuditPage)

	r.Get("/api/stats", api.Stats)
	r.Get("/api/docs", api.ListDocs)
	r.Get("/api/docs/{id}", api.GetDoc)
	r.Post("/api/docs", api.IngestDoc)
	r.Post("/api/docs/batch", api.IngestBatch)
	r.Post("/api/docs/{id}/update", api.UpdateDoc)
	r.Post("/api/docs/{id}/delete", api.DeleteDoc)
	r.Post("/api/docs/{id}/purge", api.PurgeDoc)

	r.Get("/api/segments", api.ListSegments)
	r.Get("/api/segments/{id}", api.GetSegment)
	r.Post("/api/segments/seal", api.SealSegments)
	r.Post("/api/refresh", api.RefreshNow)
	r.Post("/api/merge", api.MergeNow)
	r.Post("/api/retention/sweep", api.RetentionSweep)

	r.Get("/api/search", api.Search)
	r.Get("/api/search/multi", api.MultiSearch)
	r.Get("/api/suggest", api.Suggest)
	r.Get("/api/rank/stats", api.RankStats)
	r.Get("/api/rank/top", api.TopTerms)
	r.Get("/api/quota", api.GetQuota)
	r.Put("/api/quota", api.SetQuota)
	r.Get("/api/health", api.Health)

	r.Get("/api/audit", api.ListAudit)
	r.Get("/api/audit/{id}", api.GetAuditEntry)
	return r
}
