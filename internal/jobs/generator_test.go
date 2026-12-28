package jobs

import (
	"context"
	"testing"
	"time"
)

func TestEx5_Burst(t *testing.T) {
	p := NewPool(Config{Workers: 1, BackgroundJobQueueSize: 50}, NewStore())
	if got := Burst(p, 80, time.Millisecond); got != 50 {
		t.Fatalf("accepted %d, want 50", got)
	}
}

func TestEx5_GenerateKeepsSubmittingAndStops(t *testing.T) {
	p := NewPool(Config{Workers: 1, BackgroundJobQueueSize: 1000}, NewStore())
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	done := make(chan struct{})
	go func() {
		Generate(ctx, p, 500, time.Millisecond)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Generate did not return after ctx ended")
	}
	if _, bg := p.Queued(); bg < 50 || bg > 120 {
		t.Fatalf("queued %d jobs in 200ms at 500/s, want about 100", bg)
	}
}
