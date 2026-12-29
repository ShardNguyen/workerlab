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

	mux.HandleFunc("POST /ops", func(w http.ResponseWriter, r *http.Request) {
		// Validate if request can be parsed
		var req opRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON")
			return
		}

		// Validate the request's operation
		if req.A == nil || req.B == nil || !jobs.ValidOp(req.Op) {
			writeError(w, http.StatusBadRequest, "need a, b and op (one of + - * /)")
			return
		}

		// Submit the operation.
		id, err := pool.SubmitUser(jobs.Op{
			A:  *req.A,
			Op: req.Op,
			B:  *req.B,
		})

		if err != nil {
			writeError(w, http.StatusServiceUnavailable, err.Error())
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]string{"id": id})
	})

	mux.HandleFunc("GET /ops/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		record, exist := store.Get(id)

		if !exist {
			writeError(w, http.StatusNotFound, "Record does not exist")
			return
		}

		writeJSON(w, http.StatusOK, record)
	})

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
