// Package drills is the warm-up: the three channel moves the server is built from.
package drills

import "sync"

// SquareAll squares every number using `workers` goroutines.
// The order of the output does not matter.
func SquareAll(nums []int, workers int) []int {
	in := make(chan int)
	out := make(chan int, len(nums))

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := range in { // ends when in is closed and empty
				out <- n * n
			}
		}()
	}
	for _, n := range nums {
		in <- n
	}
	close(in)
	wg.Wait()
	close(out)

	var res []int
	for v := range out {
		res = append(res, v)
	}
	return res
}

// TrySend puts v on ch only if it can do so without blocking.
// It reports whether the value was sent.
func TrySend(ch chan int, v int) bool {
	select {
	case ch <- v:
		return true
	default:
		return false
	}
}

// Drain reads from ch until it is closed and returns the sum.
func Drain(ch <-chan int) int {
	sum := 0
	for v := range ch {
		sum += v
	}
	return sum
}
