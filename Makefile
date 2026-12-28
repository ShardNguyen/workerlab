# make test ex=3   run one exercise
# make test-all    run everything
test:
	go test -race -run 'Ex$(ex)_' ./...
test-all:
	go test -race ./...
one-queue:
	go run ./cmd/server -user-workers=0
two-queues:
	go run ./cmd/server -user-workers=10
measure:
	go run ./cmd/measure -n 5
goroutines:
	curl -s 'http://localhost:6060/debug/pprof/goroutine?debug=1'
cpu:
	go tool pprof -top 'http://localhost:6060/debug/pprof/profile?seconds=10'
