package jobs

import (
	"context"
	"errors"
	"time"
)

var (
	ErrQueueFull = errors.New("queue is full")
	ErrClosed    = errors.New("server is shutting down")
)

// Config sizes the pool.
type Config struct {
	Workers             int // total number of workers
	UserWorkers         int // workers reserved for users; 0 means one shared queue
	UserQueueSize       int // only used when UserWorkers > 0
	BackgroundQueueSize int // also the shared queue's size
}

// Pool is a fixed set of workers fed by buffered channels.
type Pool struct {
	cfg   Config
	store *Store

	// TODO(ex3): a buffered channel of Job, a sync.WaitGroup, an ID counter.
	// TODO(ex6): a second channel for users.
	// TODO(ex7): what you need to close the channels safely and to give up
	// when time runs out.
}

// NewPool creates the queues. No worker runs until Start.
func NewPool(cfg Config, store *Store) *Pool {
	// TODO(ex3)
	return &Pool{cfg: cfg, store: store}
}

// Start launches exactly cfg.Workers goroutines.
func (p *Pool) Start() {
	// TODO(ex3): each worker loops over the channel and runs the jobs.
	// A background job only sleeps for job.Duration. A user job goes
	// running -> done or failed in the store.
	// TODO(ex6): the first cfg.UserWorkers workers read only the user queue.
}

// SubmitUser queues a user operation without blocking and returns its ID.
// It returns ErrQueueFull when there is no room.
func (p *Pool) SubmitUser(op Op) (string, error) {
	// TODO(ex3): the job must be visible as "queued" while it waits.
	// Think: should you store it before or after sending it?
	return "", errTODO
}

// SubmitBackground queues a fake job that takes d. Do not store its result.
func (p *Pool) SubmitBackground(d time.Duration) error {
	// TODO(ex3)
	return errTODO
}

// Queued returns how many jobs are waiting. With one shared queue,
// user is always 0 and everything is counted as background.
func (p *Pool) Queued() (user, background int) {
	// TODO(ex3): len() works on a buffered channel.
	return 0, 0
}

// Shutdown stops new jobs and waits for queued ones to finish. If ctx ends
// first, the remaining jobs are abandoned (user jobs become "failed") and
// ctx.Err() is returned.
func (p *Pool) Shutdown(ctx context.Context) error {
	// TODO(ex7): sending on a closed channel panics. How do you prevent it?
	return errTODO
}
