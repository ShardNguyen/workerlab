package jobs

import "errors"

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

// Compute evaluates one operation.
func Compute(op Op) (float64, error) {
	// TODO(ex1): handle the four operators and the three errors above.
	// JSON cannot encode Inf or NaN, so look at math.IsInf and math.IsNaN.
	return 0, errTODO
}
