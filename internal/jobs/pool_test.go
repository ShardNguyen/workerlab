package jobs

import (
	"context"
	"errors"
	"testing"
	"time"
)

func testConfig() Config {
	return Config{Workers: 4, UserJobQueueSize: 10, BackgroundJobQueueSize: 1000}
}

// waitFor polls until the job is done or failed.
func waitFor(t *testing.T, s *Store, id string, timeout time.Duration) Record {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if r, ok := s.Get(id); ok && (r.Status == Done || r.Status == Failed) {
			return r
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("job %q did not finish within %v", id, timeout)
	return Record{}
}

// stop shuts a pool down at the end of a test.
func stop(t *testing.T, p *Pool) {
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		_ = p.Shutdown(ctx)
	})
}

func TestEx3_RunsAJob(t *testing.T) {
	s := NewStore()
	p := NewPool(testConfig(), s)
	p.Start()
	stop(t, p)

	id, err := p.SubmitUser(Op{6, "*", 7})
	if err != nil {
		t.Fatal(err)
	}
	r := waitFor(t, s, id, time.Second)
	if r.Status != Done || r.Result == nil || *r.Result != 42 {
		t.Fatalf("got %+v", r)
	}
}

func TestEx3_DivideByZeroFails(t *testing.T) {
	s := NewStore()
	p := NewPool(testConfig(), s)
	p.Start()
	stop(t, p)

	id, err := p.SubmitUser(Op{1, "/", 0})
	if err != nil {
		t.Fatal(err)
	}
	if r := waitFor(t, s, id, time.Second); r.Status != Failed || r.Error == "" {
		t.Fatalf("got %+v", r)
	}
}

// No Start() here, so nothing leaves the queue.
func TestEx3_FullQueueRejects(t *testing.T) {
	s := NewStore()
	p := NewPool(Config{Workers: 1, BackgroundJobQueueSize: 1}, s)

	id, err := p.SubmitUser(Op{1, "+", 1})
	if err != nil {
		t.Fatal(err)
	}
	if r, ok := s.Get(id); !ok || r.Status != Queued {
		t.Fatalf("a waiting job should be stored as queued, got %+v, %v", r, ok)
	}

	done := make(chan error, 1)
	go func() {
		_, err := p.SubmitUser(Op{2, "+", 2})
		done <- err
	}()
	select {
	case err := <-done:
		if !errors.Is(err, ErrQueueFull) {
			t.Fatalf("error = %v, want ErrQueueFull", err)
		}
	case <-time.After(time.Second):
		t.Fatal("SubmitUser blocked on a full queue")
	}
}

func TestEx6_UserJobSkipsTheBacklog(t *testing.T) {
	s := NewStore()
	p := NewPool(Config{Workers: 10, UserWorkers: 2, UserJobQueueSize: 10, BackgroundJobQueueSize: 1000}, s)
	for i := 0; i < 500; i++ {
		if err := p.SubmitBackground(20 * time.Millisecond); err != nil {
			t.Fatal(err)
		}
	}
	p.Start()
	stop(t, p)

	id, err := p.SubmitUser(Op{6, "*", 7})
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, s, id, 200*time.Millisecond)
	if _, bg := p.Queued(); bg < 100 {
		t.Fatalf("only %d background jobs left; the user job did not overtake them", bg)
	}
}

func TestEx6_FullBackgroundQueueDoesNotBlockUsers(t *testing.T) {
	p := NewPool(Config{Workers: 2, UserWorkers: 1, UserJobQueueSize: 1, BackgroundJobQueueSize: 1}, NewStore())
	if err := p.SubmitBackground(time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if err := p.SubmitBackground(time.Millisecond); !errors.Is(err, ErrQueueFull) {
		t.Fatalf("error = %v, want ErrQueueFull", err)
	}
	if _, err := p.SubmitUser(Op{1, "+", 1}); err != nil {
		t.Fatalf("user queue has room, got %v", err)
	}
}

func TestEx7_ShutdownFinishesQueuedJobs(t *testing.T) {
	s := NewStore()
	p := NewPool(testConfig(), s)
	var ids []string
	for i := 0; i < 10; i++ {
		id, err := p.SubmitUser(Op{float64(i), "+", 1})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	p.Start()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := p.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		if r, _ := s.Get(id); r.Status != Done {
			t.Fatalf("job %s is %q after shutdown", id, r.Status)
		}
	}
	if _, err := p.SubmitUser(Op{1, "+", 1}); !errors.Is(err, ErrClosed) {
		t.Fatalf("submit after shutdown: error = %v, want ErrClosed", err)
	}
	if err := p.Shutdown(ctx); err != nil {
		t.Fatalf("a second Shutdown should be harmless, got %v", err)
	}
}

func TestEx7_ShutdownDeadline(t *testing.T) {
	s := NewStore()
	p := NewPool(Config{Workers: 1, BackgroundJobQueueSize: 100}, s)
	for i := 0; i < 20; i++ {
		if err := p.SubmitBackground(time.Second); err != nil {
			t.Fatal(err)
		}
	}
	id, err := p.SubmitUser(Op{1, "+", 1}) // stuck behind 20 seconds of work
	if err != nil {
		t.Fatal(err)
	}
	p.Start()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	if err := p.Shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want DeadlineExceeded", err)
	}
	if time.Since(start) > 500*time.Millisecond {
		t.Fatalf("Shutdown took %v", time.Since(start))
	}
	if r, _ := s.Get(id); r.Status != Failed {
		t.Fatalf("abandoned job is %q, want failed", r.Status)
	}
}
