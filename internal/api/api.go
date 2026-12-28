// Package api turns HTTP requests into jobs.
package api

import (
	"encoding/json"
	"net/http"

	"workerlab/internal/jobs"
)

type opRequest struct {
	A  *float64 `json:"a"` // pointers tell "missing" apart from 0
	Op string   `json:"op"`
	B  *float64 `json:"b"`
}

// New returns the server's routes.
func New(pool *jobs.Pool, store *jobs.Store) http.Handler {
	mux := http.NewServeMux()

	// TODO(ex4): register "POST /ops".
	//   400 for bad JSON, a missing a or b, or an unknown op
	//   503 when the pool refuses the job
	//   202 with {"id": "..."} otherwise

	// TODO(ex4): register "GET /ops/{id}" (see r.PathValue).
	//   404 for an unknown id, else 200 with the Record

	mux.HandleFunc("GET /stats", func(w http.ResponseWriter, r *http.Request) {
		user, bg := pool.Queued()
		writeJSON(w, http.StatusOK, map[string]int{"user_queued": user, "background_queued": bg})
	})

	return mux
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
