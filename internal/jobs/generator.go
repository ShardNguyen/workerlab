package jobs

import (
	"context"
	"errors"
	"math"
	"sync"
	"sync/atomic"
	"time"
)

// Burst queues n background jobs at once and returns how many were accepted.
func Burst(p *Pool, n int, d time.Duration) int {
	var accepted atomic.Uint64
	var wg sync.WaitGroup

	// Burst n background jobs all at once
	for i := 0; i < n; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			err := p.SubmitBackground(d)
			if err == nil {
				accepted.Add(1)
			}
		}()
	}
	wg.Wait()

	// Overflow check
	if accepted.Load() > math.MaxInt {
		return math.MaxInt
	}

	return int(accepted.Load())
}

// Generate keeps submitting about perSecond jobs until ctx ends or the pool
// closes. A full queue is not an error here: the job is simply dropped.
func Generate(ctx context.Context, p *Pool, perSecond int, d time.Duration) {
	// Make a new timer
	const interval = 10.0
	ticker := time.NewTicker(interval * time.Millisecond)
	defer ticker.Stop()

	start := time.Now()
	sent := 0
	for {
		// Return when context is done
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}

		// Calculate the amount of task that should have been done
		due := int(time.Since(start).Seconds() * float64(perSecond))

		// Send tasks until it reaches due
		// Check if pool is closed whlie doing so
		for ; sent < due; sent++ {
			if errors.Is(p.SubmitBackground(d), ErrClosed) {
				return
			}
		}
	}
}
