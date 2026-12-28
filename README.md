# workerlab: learn a worker pool by building one

You will build a server that accepts arithmetic jobs over HTTP, runs them on a
fixed set of workers, and stays fast for users while thousands of background
jobs are waiting.

Needs Go 1.22 or newer. `-race` also needs cgo and a C compiler (on Windows,
WSL is the easy route). Without `make`, copy the commands from the Makefile.

## The picture

    client --POST /ops--> handler --send--> [ buffered channel ] --recv--> workers
      |                      |                                              |
      |                      +----> store: "queued"      store: "running/done"
      +---GET /ops/{id}----> reads the store (map + RWMutex)

- **Producer:** whoever sends jobs (the HTTP handler, the generator).
- **Queue:** a buffered channel. It holds jobs until a worker is free.
- **Consumer / worker:** a goroutine that loops, taking one job at a time.
- **202 Accepted:** "I took your job, ask later." The client polls with the ID.
- **Backpressure:** when the queue is full, say no (503) instead of waiting.

## How to work

Do the exercises in order. Each has tests; a stage is finished when they pass:

    make test ex=0

Try for 20-30 minutes before opening `solution/`. Answer the questions in your
own words, then compare with `solution/ANSWERS.md`.

| Ex | File | You learn |
|----|------|-----------|
| 0 | drills/drills.go | goroutines, channels, close, select |
| 1 | internal/jobs/compute.go | errors |
| 2 | internal/jobs/store.go | RWMutex, data races |
| 3 | internal/jobs/pool.go | the worker pool |
| 4 | internal/api/api.go | 202, polling, 503 |
| 5 | internal/jobs/generator.go | load, and measuring the problem |
| 6 | internal/jobs/pool.go | separate queue, reserved workers |
| 7 | pool.go, cmd/server/main.go | graceful shutdown |
| 8 | (running server) | pprof |

## Ex 0 - Channel warm-up
Implement the three functions.
1. What happens when you send on a full buffered channel?
2. When does `for v := range ch` end?
3. Who should close a channel: the sender or the receiver?

## Ex 1 - Compute
A pure function, no concurrency. Dividing by zero is an error, not `+Inf`.
1. Why is it useful that this function knows nothing about HTTP or channels?

## Ex 2 - Result store
A map plus `sync.RWMutex`. Run the tests once **without** the lock and read
what the race detector tells you. Then add the lock.
1. How do `Lock` and `RLock` differ?
2. Why does `Get` return a `Record` and not a `*Record`?

## Ex 3 - Worker pool (one queue)
Ignore `UserWorkers` for now. Create the channel, start the workers, and submit
with a non-blocking send.
1. Why a fixed number of workers, not one goroutine per job?
2. Why must `SubmitUser` store "queued" before it sends the job?

## Ex 4 - HTTP
Then try it by hand:

    go run ./cmd/server -burst=0 -rate=0
    curl -i -d '{"a":6,"op":"*","b":7}' localhost:8080/ops
    curl -i localhost:8080/ops/1

A divide by zero is accepted (202) and later shows `failed`.
1. Why answer 202 instead of 200?
2. Why is 503 better than letting the request wait for room?

## Ex 5 - Generator, then measure the problem
**Predict first:** 100 workers, 100 ms per job, 5,000 jobs ahead of you. How
long do you wait? Write it down. Then, in two terminals:

    make one-queue
    make measure        # run it right away

The backlog drains slowly in this mode (1,000 done vs 900 new per second), so
restart the server before measuring again.
1. Show the arithmetic behind your prediction.
2. Would a bigger queue help? Would 200 workers?

## Ex 6 - Two queues, reserved workers
Give users their own channel. `UserWorkers` workers read only that one; the
rest read only the background one.

    make two-queues
    make measure

| Setup | Predicted wait | Measured wait | Background queued |
|-------|----------------|---------------|-------------------|
| one queue, 100 workers | | | |
| 90 background + 10 user | | | |

This table is your "Done when": a user job finishes quickly while thousands of
background jobs are still queued.
1. What did you give up to get this? (Think about the 10 workers when no user
   is around.)
2. What happens if users send more than 10 workers can handle?

## Ex 7 - Graceful shutdown
On Ctrl-C: stop taking requests, finish queued jobs, give up after `-drain`
(10 s). If you have your own ex-9, reuse its pattern here.
1. Why shut down HTTP before the pool?
2. What goes wrong if one goroutine closes a channel while another sends?
3. Jobs live in memory. What happens to them if the process is killed?

## Ex 8 - Profile it
With `make two-queues` running:

    make goroutines     # save the output
    make cpu            # save the output

1. Find your 100 workers. How many are sleeping in `run`, how many are waiting
   on a channel, and why those numbers?
2. The workers are all busy, so why is CPU use so low?

## Stretch goals
1. **Borrowing:** let idle background workers also help with user jobs, giving
   user jobs priority. Is a single `select` over two channels enough for
   priority? (Look up how `select` chooses between ready cases.)
2. **Memory:** the store grows forever. Delete finished records after a minute.
3. **CPU-bound jobs:** replace the sleep with a busy loop. How many workers
   make sense now? Compare CPU profiles.
4. **Metrics:** add the average queue wait to `/stats`.
5. **Separate consumer process:** what would you need if the workers ran on
   another machine? (A broker such as Redis or RabbitMQ, and acknowledgements.)
