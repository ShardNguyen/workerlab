package drills

import (
	"slices"
	"testing"
)

func TestEx0_SquareAll(t *testing.T) {
	got := SquareAll([]int{1, 2, 3, 4, 5}, 3)
	slices.Sort(got)
	if want := []int{1, 4, 9, 16, 25}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestEx0_TrySend(t *testing.T) {
	ch := make(chan int, 1)
	if !TrySend(ch, 1) {
		t.Fatal("first send should succeed: the buffer has room")
	}
	if TrySend(ch, 2) {
		t.Fatal("second send should fail: the buffer is full")
	}
}

func TestEx0_Drain(t *testing.T) {
	ch := make(chan int, 3)
	ch <- 1
	ch <- 2
	ch <- 3
	close(ch)
	if got := Drain(ch); got != 6 {
		t.Fatalf("got %d, want 6", got)
	}
}
