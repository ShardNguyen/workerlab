package jobs

import (
	"errors"
	"testing"
)

func TestEx1_Compute(t *testing.T) {
	cases := []struct {
		name string
		op   Op
		want float64
		err  error
	}{
		{"add", Op{6, "+", 7}, 13, nil},
		{"subtract", Op{6, "-", 7}, -1, nil},
		{"multiply", Op{6, "*", 7}, 42, nil},
		{"divide", Op{7, "/", 2}, 3.5, nil},
		{"divide by zero", Op{1, "/", 0}, 0, ErrDivideByZero},
		{"unknown operator", Op{1, "%", 2}, 0, ErrUnknownOp},
		{"overflow", Op{1e308, "*", 10}, 0, ErrNotFinite},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Compute(c.op)
			if !errors.Is(err, c.err) {
				t.Fatalf("error = %v, want %v", err, c.err)
			}
			if got != c.want {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}
