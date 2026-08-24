package console

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

var (
	errNotFound = &httpError{status: http.StatusNotFound, message: "not found"}
	errBadBody  = &httpError{status: http.StatusBadRequest, message: "bad request body"}
)

type httpError struct {
	status  int
	message string
}

func (e *httpError) Error() string {
	return e.message
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, err error) {
	if he, ok := err.(*httpError); ok {
		status = he.status
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func chiURL(r *http.Request, key string) string {
	return chi.URLParam(r, key)
}

func decodeBody(r *http.Request, v any) error {
	return json.NewDecoder(r.Body).Decode(v)
}

func itoa(v int) string {
	return strconv.Itoa(v)
}

func boolText(b bool) string {
	if b {
		return "是"
	}
	return "否"
}
