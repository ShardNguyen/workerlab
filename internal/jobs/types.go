// Package jobs holds the work, the results and the worker pool.
package jobs

import "time"

type Status string

const (
	Queued  Status = "queued"
	Running Status = "running"
	Done    Status = "done"
	Failed  Status = "failed"
)

// Op is what a user asks for.
type Op struct {
	A  float64
	Op string
	B  float64
}

// Record is what GET /ops/{id} returns.
type Record struct {
	ID     string   `json:"id"`
	Status Status   `json:"status"`
	Result *float64 `json:"result,omitempty"` // pointer, so that a result of 0 is still shown
	Error  string   `json:"error,omitempty"`
}

// Job is what travels through a channel to a worker.
type Job struct {
	ID         string
	Op         Op
	Background bool
	Duration   time.Duration // how long a fake background job takes
}
