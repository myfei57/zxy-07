package ingest

import (
	"docindex/internal/store"
)

// Batch is a set of documents to ingest together.
type Batch struct {
	Docs []DocInput `json:"docs"`
}

// DocInput is one raw document submission.
type DocInput struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

// Receive ingests a batch of documents, returning those accepted and skipped.
func Receive(state *store.State, batch Batch) (accepted []*store.Document, skipped int, err error) {
	for _, in := range batch.Docs {
		d, aerr := Accept(state, in.Title, in.Body)
		if aerr != nil {
			skipped++
			continue
		}
		accepted = append(accepted, d)
	}
	return accepted, skipped, nil
}
