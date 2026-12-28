package jobs

import (
	"errors"
	"math"
)

var (
	ErrDivideByZero = errors.New("divide by zero")
	ErrUnknownOp    = errors.New("unknown operator")
	ErrNotFinite    = errors.New("result is not a finite number")
)

// ValidOp reports whether op is one of + - * /.
func ValidOp(op string) bool {
	switch op {
	case "+", "-", "*", "/":
		return true
	}
	return false
}

// Compute evaluates one operation.
func Compute(op Op) (float64, error) {
	var r float64
	switch op.Op {
	case "+":
		r = op.A + op.B
	case "-":
		r = op.A - op.B
	case "*":
		r = op.A * op.B
	case "/":
		if op.B == 0 {
			return 0, ErrDivideByZero
		}
		r = op.A / op.B
	default:
		return 0, ErrUnknownOp
	}
	// JSON cannot encode Inf or NaN.
	if math.IsInf(r, 0) || math.IsNaN(r) {
		return 0, ErrNotFinite
	}
	return r, nil
}
