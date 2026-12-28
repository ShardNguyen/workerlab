// Package drills is the warm-up: the three channel moves the server is built from.
package drills

import "sync"

// SquareAll squares every number using `workers` goroutines.
// The order of the output does not matter.
func SquareAll(nums []int, workers int) []int {
	inCh := make(chan int)
	outCh := make(chan int, len(nums))

	// Start `workers` goroutines to read from inCh, square the numbers, and send them to outCh.
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := range inCh {
				outCh <- n * n
			}
		}()
	}

	// Send all numbers to inCh and close it.
	for _, n := range nums {
		inCh <- n
	}
	close(inCh)

	// Wait for all workers to finish and close outCh.
	wg.Wait()
	close(outCh)

	result := make([]int, 0, len(nums))
	for n := range outCh {
		result = append(result, n)
	}
	return result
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
