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

const shutdownMessage = "server shut down before the job finished"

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

	userQ chan Job // same channel as bgQ when UserWorkers == 0
	bgQ   chan Job

	mu     sync.RWMutex // guards closed, so nobody sends on a closed channel
	closed bool

	nextID atomic.Uint64
	wg     sync.WaitGroup
	ctx    context.Context // cancelled when shutdown runs out of time
	cancel context.CancelFunc
}

// NewPool creates the queues. No worker runs until Start.
func NewPool(cfg Config, store *Store) *Pool {
	p := &Pool{cfg: cfg, store: store}
	p.ctx, p.cancel = context.WithCancel(context.Background())
	p.bgQ = make(chan Job, cfg.BackgroundQueueSize)
	p.userQ = p.bgQ
	if cfg.UserWorkers > 0 {
		p.userQ = make(chan Job, cfg.UserQueueSize)
	}
	return p
}

// Start launches exactly cfg.Workers goroutines.
func (p *Pool) Start() {
	for i := 0; i < p.cfg.Workers; i++ {
		q := p.bgQ
		if i < p.cfg.UserWorkers {
			q = p.userQ
		}
		p.wg.Add(1)
		go p.worker(q)
	}
}

func (p *Pool) worker(q <-chan Job) {
	defer p.wg.Done()
	for job := range q {
		p.run(job)
	}
}

func (p *Pool) run(job Job) {
	if job.Background {
		select {
		case <-time.After(job.Duration): // pretend to work
		case <-p.ctx.Done():
		}
		return
	}
	if p.ctx.Err() != nil {
		p.store.Put(Record{ID: job.ID, Status: Failed, Error: shutdownMessage})
		return
	}
	p.store.Put(Record{ID: job.ID, Status: Running})
	v, err := Compute(job.Op)
	if err != nil {
		p.store.Put(Record{ID: job.ID, Status: Failed, Error: err.Error()})
		return
	}
	p.store.Put(Record{ID: job.ID, Status: Done, Result: &v})
}

// SubmitUser queues a user operation without blocking and returns its ID.
func (p *Pool) SubmitUser(op Op) (string, error) {
	id := strconv.FormatUint(p.nextID.Add(1), 10)
	// Store BEFORE sending. Otherwise a fast worker could write "done"
	// and we would then overwrite it with "queued".
	p.store.Put(Record{ID: id, Status: Queued})
	if err := p.trySend(p.userQ, Job{ID: id, Op: op}); err != nil {
		p.store.Delete(id)
		return "", err
	}
	return id, nil
}

// SubmitBackground queues a fake job that takes d. Its result is not stored,
// so the map does not grow forever.
func (p *Pool) SubmitBackground(d time.Duration) error {
	return p.trySend(p.bgQ, Job{Background: true, Duration: d})
}

func (p *Pool) trySend(q chan Job, job Job) error {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.closed {
		return ErrClosed
	}
	select {
	case q <- job:
		return nil
	default:
		return ErrQueueFull
	}
}

// Queued returns how many jobs are waiting. With one shared queue,
// user is always 0 and everything is counted as background.
func (p *Pool) Queued() (user, background int) {
	if p.cfg.UserWorkers > 0 {
		user = len(p.userQ)
	}
	return user, len(p.bgQ)
}

// Shutdown stops new jobs and waits for queued ones to finish. If ctx ends
// first, the remaining jobs are abandoned and ctx.Err() is returned.
func (p *Pool) Shutdown(ctx context.Context) error {
	p.mu.Lock()
	if !p.closed {
		p.closed = true
		close(p.bgQ)
		if p.cfg.UserWorkers > 0 {
			close(p.userQ)
		}
	}
	p.mu.Unlock()

	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		p.cancel() // workers now skip through what is left
		<-done
		return ctx.Err()
	}
}
