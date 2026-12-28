package jobs

import (
	"context"
	"time"
)

// Burst queues n background jobs at once and returns how many were accepted.
func Burst(p *Pool, n int, d time.Duration) int {
	// TODO(ex5)
	return 0
}

// Generate keeps submitting about perSecond jobs until ctx ends or the pool
// closes. A full queue is not an error here: the job is simply dropped.
func Generate(ctx context.Context, p *Pool, perSecond int, d time.Duration) {
	// TODO(ex5): use a time.Ticker and select on ctx.Done().
}
