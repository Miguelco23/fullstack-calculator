// Package calculator implements the arithmetic operations.
//
// Operands must be finite. For finite operands, a result is never NaN,
// infinite or negative zero: operations with no valid result return an error.
package calculator

import (
	"errors"
	"math"
)

var (
	ErrDivisionByZero     = errors.New("division by zero")
	ErrNegativeSquareRoot = errors.New("square root of a negative number")
	ErrUndefinedPower     = errors.New("power has no real result")
	ErrOverflow           = errors.New("result is too large")
)

// Add returns a + b.
func Add(a, b float64) (float64, error) {
	return finite(a + b)
}

// Subtract returns a - b.
func Subtract(a, b float64) (float64, error) {
	return finite(a - b)
}

// Multiply returns a * b.
func Multiply(a, b float64) (float64, error) {
	return finite(a * b)
}

// Divide returns a / b.
func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrDivisionByZero
	}
	return finite(a / b)
}

// Power returns a raised to b. 0 raised to 0 is 1.
func Power(a, b float64) (float64, error) {
	zeroToNegative := a == 0 && b < 0
	negativeToFraction := a < 0 && b != math.Trunc(b)
	if zeroToNegative || negativeToFraction {
		return 0, ErrUndefinedPower
	}
	return finite(math.Pow(a, b))
}

// Sqrt returns the square root of value.
func Sqrt(value float64) (float64, error) {
	if value < 0 {
		return 0, ErrNegativeSquareRoot
	}
	return finite(math.Sqrt(value))
}

// Percentage returns percent % of value.
func Percentage(percent, value float64) (float64, error) {
	// Multiplying first is more accurate: 7% of 100 is 7, not 7.000000000000001.
	product := percent * value
	if math.IsInf(product, 0) {
		// The product can overflow when the result does not: 1e308% of 10.
		// Scale down and back up by a power of two, which adds no rounding error.
		const scale = 128
		return finite(percent / scale * value / 100 * scale)
	}
	return finite(product / 100)
}

// finite rejects overflowed results and turns negative zero into zero.
func finite(result float64) (float64, error) {
	if math.IsInf(result, 0) {
		return 0, ErrOverflow
	}
	if result == 0 {
		return 0, nil
	}
	return result, nil
}
