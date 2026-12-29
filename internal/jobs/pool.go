package jobs

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

var (
	ErrQueueFull = errors.New("queue is full")
	ErrClosed    = errors.New("server is shutting down")
)

// Config sizes the pool.
type Config struct {
	Workers                int // total number of workers
	UserWorkers            int // workers reserved for users; 0 means one shared queue
	UserJobQueueSize       int // how many user jobs can wait in their own queue; apply when UserWorkers > 0
	BackgroundJobQueueSize int // how many jobs can wait in the background queue
}

// Pool is a fixed set of workers fed by buffered channels.
type Pool struct {
	cfg          Config
	store        *Store
	jobQueue     chan Job
	userJobQueue chan Job
	wg           sync.WaitGroup
	id           atomic.Uint64

	// TODO(ex7): what you need to close the channels safely and to give up
	// when time runs out.
}

// NewPool creates the queues. No worker runs until Start.
func NewPool(cfg Config, store *Store) *Pool {
	p := &Pool{
		cfg:          cfg,
		store:        store,
		jobQueue:     make(chan Job, cfg.BackgroundJobQueueSize),
		userJobQueue: make(chan Job, cfg.UserJobQueueSize)}

	// Share with job queue if there are no user workers
	if cfg.UserWorkers < 1 {
		p.userJobQueue = p.jobQueue
	}

	return p
}

// Start launches exactly cfg.Workers goroutines.
func (p *Pool) Start() {
	// Start the workers
	i := 0

	for ; i < p.cfg.UserWorkers; i++ {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			for job := range p.userJobQueue {
				p.run(job)
			}
		}()
	}

	for ; i < p.cfg.Workers; i++ {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			for job := range p.jobQueue {
				p.run(job)
			}
		}()
	}
}

// This function simply runs the jobs
func (p *Pool) run(job Job) {
	if job.Background {
		time.Sleep(job.Duration)
		return
	}

	record := Record{
		ID:     job.ID,
		Status: Running,
	}

	// To save as running
	p.store.Put(record)

	// To save done or failed later
	defer func() { p.store.Put(record) }()
	result, err := Compute(job.Op)

	if err != nil {
		record.Status = Failed
		record.Error = err.Error()
		return
	}

	record.Result = &result
	record.Status = Done
}

// SubmitUser queues a user operation without blocking and returns its ID.
// It returns ErrQueueFull when there is no room.
func (p *Pool) SubmitUser(op Op) (string, error) {
	job := Job{
		ID:         strconv.FormatUint(p.id.Add(1), 10),
		Op:         op,
		Background: false,
	}

	record := Record{
		ID:     job.ID,
		Status: Queued,
	}
	p.store.Put(record)

	select {
	case p.userJobQueue <- job:
		return job.ID, nil
	default:
		p.store.Delete(job.ID)
		return "", ErrQueueFull

	}
}

// SubmitBackground queues a fake job that takes d. Do not store its result.
func (p *Pool) SubmitBackground(d time.Duration) error {
	// TODO(ex3)
	job := Job{
		Background: true,
		Duration:   d,
	}

	select {
	case p.jobQueue <- job:
		return nil
	default:
		p.store.Delete(job.ID)
		return ErrQueueFull
	}
}

// Queued returns how many jobs are waiting. With one shared queue,
// user is always 0 and everything is counted as background.
func (p *Pool) Queued() (user, background int) {
	if p.cfg.UserWorkers > 0 {
		return len(p.userJobQueue), len(p.jobQueue)
	}
	return 0, len(p.jobQueue)
}

// Shutdown stops new jobs and waits for queued ones to finish. If ctx ends
// first, the remaining jobs are abandoned (user jobs become "failed") and
// ctx.Err() is returned.
func (p *Pool) Shutdown(ctx context.Context) error {
	// TODO(ex7): sending on a closed channel panics. How do you prevent it?
	return errTODO
}
