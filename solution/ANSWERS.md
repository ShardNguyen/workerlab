# Answers and measured results

## Results from the reference solution
Linux, 2 CPUs, Go 1.27.5, default flags, `measure -n 5`.

| Setup | User wait | Background queued at submit |
|-------|-----------|-----------------------------|
| one queue, 100 workers | 4.93 s | about 4,830-4,890 |
| 90 background + 10 user | 1 ms or less | about 4,910 |

Goroutine profile (two queues): 90 workers sleeping in `run`, 10 waiting to
receive. CPU profile: 60 ms of samples in 10 s (0.6%).

## Questions
**Ex 0.** (1) The sender blocks until there is room. (2) When the channel is
closed and empty. (3) The sender: sending on a closed channel panics.

**Ex 1.** It can be tested directly, with no server or timing involved.

**Ex 2.** (1) `Lock` is exclusive; any number of `RLock` holders can run
together, but not alongside a writer. (2) The caller gets a copy of the struct,
so it cannot change what is in the map. (The `*float64` is still shared, which
is fine because nobody changes it after it is stored.)

**Ex 3.** (1) It bounds memory and concurrency, and protects whatever the jobs
use. (2) A fast worker could write "done" first, and a later "queued" would
overwrite it.

**Ex 4.** (1) The work is accepted but not finished. (2) The client learns at
once and can retry later; waiting requests would pile up without limit.

**Ex 5.** (1) 5,000 jobs x 0.1 s / 100 workers = 5 s. (2) A bigger queue only
allows a longer wait. 200 workers halves it to about 2.5 s, but the user still
waits behind everyone.

**Ex 6.** (1) Background capacity drops from 1,000 to 900 jobs/s, and reserved
workers sit idle when there are no users. (2) The user queue fills, then 503.

**Ex 7.** (1) So no handler is still submitting while the queues close. (2) A
panic. Here the mutex and the `closed` flag prevent it, including for the
generator, which HTTP shutdown does not stop. (3) They are lost. Surviving that
needs a durable queue.

**Ex 8.** (1) 90 sleep in background jobs; the 10 reserved workers wait on an
empty user queue. (2) A sleeping goroutine uses no CPU. The jobs imitate
waiting, such as network calls, not computing.
