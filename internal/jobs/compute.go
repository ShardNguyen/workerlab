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

var errTODO = errors.New("TODO: not implemented yet")

// ValidOp reports whether op is one of + - * /.
func ValidOp(op string) bool {
	switch op {
	case "+", "-", "*", "/":
		return true
	}
	return false
}

// Calculate performs the operation specified in op and returns the result or an error if the operation is invalid.
func calculate(op Op) (float64, error) {
	switch op.Op {
	case "+":
		return op.A + op.B, nil
	case "-":
		return op.A - op.B, nil
	case "*":
		return op.A * op.B, nil
	case "/":
		if op.B == 0 {
			return 0, ErrDivideByZero
		}
		return op.A / op.B, nil
	default:
		return 0, ErrUnknownOp
	}
}

// Compute evaluates one operation.
func Compute(op Op) (float64, error) {
	// TODO(ex1): handle the four operators and the three errors above.
	// JSON cannot encode Inf or NaN, so look at math.IsInf and math.IsNaN.
	result, err := calculate(op)

	if err != nil {
		return 0, err
	}

	if math.IsNaN(result) || math.IsInf(result, 0) { // Check for NaN or overflow
		return 0, ErrNotFinite
	}

	return result, nil
}
