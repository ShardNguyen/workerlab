// Package drills is the warm-up: the three channel moves the server is built from.
package drills

// SquareAll squares every number using `workers` goroutines.
// The order of the output does not matter.
func SquareAll(nums []int, workers int) []int {
	// TODO(ex0): make an input and an output channel, start the workers,
	// send the numbers, close the input, wait with a sync.WaitGroup,
	// then collect the results.
	// Think: what happens if the output channel has no buffer?
	return nil
}

// TrySend puts v on ch only if it can do so without blocking.
// It reports whether the value was sent.
func TrySend(ch chan int, v int) bool {
	// TODO(ex0): use select with a default case.
	return false
}

// Drain reads from ch until it is closed and returns the sum.
func Drain(ch <-chan int) int {
	// TODO(ex0): use for ... range.
	return 0
}
