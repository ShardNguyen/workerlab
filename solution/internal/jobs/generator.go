package jobs

import (
	"context"
	"errors"
	"time"
)

// Burst queues n background jobs at once and returns how many were accepted.
func Burst(p *Pool, n int, d time.Duration) int {
	accepted := 0
	for i := 0; i < n; i++ {
		if p.SubmitBackground(d) == nil {
			accepted++
		}
	}
	return accepted
}

// Generate keeps submitting about perSecond jobs until ctx ends or the pool
// closes. A full queue is not an error here: the job is simply dropped.
func Generate(ctx context.Context, p *Pool, perSecond int, d time.Duration) {
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	start := time.Now()
	sent := 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		// Work from elapsed time, so a late tick does not lower the rate.
		due := int(time.Since(start).Seconds() * float64(perSecond))
		for ; sent < due; sent++ {
			if errors.Is(p.SubmitBackground(d), ErrClosed) {
				return
			}
		}
	}
}
