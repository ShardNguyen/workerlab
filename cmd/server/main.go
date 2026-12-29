// Command server runs the worker pool behind HTTP.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"net/http/pprof"
	"os/signal"
	"syscall"
	"time"

	"workerlab/internal/api"
	"workerlab/internal/jobs"
)

func main() {
	var cfg jobs.Config
	addr := flag.String("addr", "localhost:8080", "API address")
	pprofAddr := flag.String("pprof", "localhost:6060", "pprof address")
	flag.IntVar(&cfg.Workers, "workers", 100, "total workers")
	flag.IntVar(&cfg.UserWorkers, "user-workers", 0, "workers reserved for users (0 = one shared queue)")
	flag.IntVar(&cfg.UserJobQueueSize, "user-queue", 100, "user queue size")
	flag.IntVar(&cfg.BackgroundJobQueueSize, "bg-queue", 10000, "background (or shared) queue size")
	burst := flag.Int("burst", 5000, "background jobs submitted at startup")
	rate := flag.Int("rate", 900, "background jobs per second after that")
	jobTime := flag.Duration("job-time", 100*time.Millisecond, "duration of a background job")
	drain := flag.Duration("drain", 10*time.Second, "time allowed for shutdown")
	flag.Parse()

	if cfg.Workers < 1 || cfg.UserWorkers < 0 || cfg.UserWorkers >= cfg.Workers {
		log.Fatal("need workers >= 1 and 0 <= user-workers < workers")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	store := jobs.NewStore()
	pool := jobs.NewPool(cfg, store)
	pool.Start()
	log.Printf("burst: %d background jobs accepted", jobs.Burst(pool, *burst, *jobTime))
	go jobs.Generate(ctx, pool, *rate, *jobTime)

	go servePprof(*pprofAddr)

	srv := &http.Server{Addr: *addr, Handler: api.New(pool, store), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		log.Printf("listening on http://%s (%d workers, %d reserved for users)", *addr, cfg.Workers, cfg.UserWorkers)
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	stop() // a second Ctrl-C now kills the process
	log.Print("shutting down")

	// Stop the HTTP server (srv.Shutdown), then the workers (pool.Shutdown), both within *drain.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), *drain)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil { // HTTP first: no new requests
		log.Printf("http shutdown: %v", err)
	}
	if err := pool.Shutdown(shutdownCtx); err != nil {
		log.Printf("gave up on remaining jobs: %v", err)
	}
	log.Print("bye")
}

// servePprof uses its own address so profiles are never on the public port.
func servePprof(addr string) {
	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Printf("pprof: %v", err)
	}
}
