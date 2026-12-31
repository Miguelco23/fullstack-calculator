package calculator

import (
	"errors"
	"math"
	"testing"
)

type testCase struct {
	name    string
	a, b    float64
	want    float64
	wantErr error
}

func runCases(t *testing.T, operation func(a, b float64) (float64, error), tests []testCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := operation(tt.a, tt.b)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("(%v, %v): got error %v, want %v", tt.a, tt.b, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("(%v, %v): got %v, want %v", tt.a, tt.b, got, tt.want)
			}
			// -0 == 0 in Go, so the comparison above cannot catch it.
			if got == 0 && math.Signbit(got) {
				t.Errorf("(%v, %v): got negative zero", tt.a, tt.b)
			}
		})
	}
}

var negativeZero = math.Copysign(0, -1)

func TestAdd(t *testing.T) {
	runCases(t, Add, []testCase{
		{name: "integers", a: 2, b: 3, want: 5},
		{name: "opposite signs", a: -5, b: 5, want: 0},
		{name: "result is not rounded", a: 0.1, b: 0.2, want: 0.30000000000000004},
		{name: "negative zero", a: negativeZero, b: negativeZero, want: 0},
		{name: "overflow", a: math.MaxFloat64, b: math.MaxFloat64, wantErr: ErrOverflow},
	})
}

func TestSubtract(t *testing.T) {
	runCases(t, Subtract, []testCase{
		{name: "negative result", a: 5, b: 8, want: -3},
		{name: "negative operand", a: 5, b: -8, want: 13},
		{name: "negative zero", a: negativeZero, b: 0, want: 0},
		{name: "negative overflow", a: -math.MaxFloat64, b: math.MaxFloat64, wantErr: ErrOverflow},
	})
}

func TestMultiply(t *testing.T) {
	runCases(t, Multiply, []testCase{
		{name: "integers", a: 6, b: 7, want: 42},
		{name: "two negatives", a: -6, b: -7, want: 42},
		{name: "negative zero", a: 0, b: -5, want: 0},
		{name: "underflow", a: 1e-200, b: 1e-200, want: 0},
		{name: "negative underflow", a: -1e-200, b: 1e-200, want: 0},
		{name: "overflow", a: 1e308, b: 10, wantErr: ErrOverflow},
		{name: "negative overflow", a: 1e308, b: -10, wantErr: ErrOverflow},
	})
}

func TestDivide(t *testing.T) {
	runCases(t, Divide, []testCase{
		{name: "fraction", a: 10, b: 4, want: 2.5},
		{name: "zero dividend", a: 0, b: 5, want: 0},
		{name: "negative zero", a: 0, b: -5, want: 0},
		{name: "by zero", a: 1, b: 0, wantErr: ErrDivisionByZero},
		{name: "by negative zero", a: 1, b: negativeZero, wantErr: ErrDivisionByZero},
		{name: "zero by zero", a: 0, b: 0, wantErr: ErrDivisionByZero},
		{name: "overflow", a: 1e308, b: 0.1, wantErr: ErrOverflow},
	})
}

func TestPower(t *testing.T) {
	runCases(t, Power, []testCase{
		{name: "integers", a: 2, b: 10, want: 1024},
		{name: "negative exponent", a: 2, b: -1, want: 0.5},
		{name: "fractional exponent", a: 9, b: 0.5, want: 3},
		{name: "negative base, odd exponent", a: -2, b: 3, want: -8},
		{name: "negative base, negative exponent", a: -2, b: -2, want: 0.25},
		{name: "zero to zero", a: 0, b: 0, want: 1},
		{name: "zero to positive", a: 0, b: 2, want: 0},
		{name: "negative zero", a: negativeZero, b: 3, want: 0},
		{name: "underflow", a: 10, b: -400, want: 0},
		{name: "zero to negative", a: 0, b: -1, wantErr: ErrUndefinedPower},
		{name: "negative base, fractional exponent", a: -8, b: 0.5, wantErr: ErrUndefinedPower},
		{name: "overflow", a: 10, b: 400, wantErr: ErrOverflow},
		{name: "negative overflow", a: -10, b: 401, wantErr: ErrOverflow},
	})
}

func TestSqrt(t *testing.T) {
	sqrt := func(value, _ float64) (float64, error) { return Sqrt(value) }
	runCases(t, sqrt, []testCase{
		{name: "perfect square", a: 9, want: 3},
		{name: "irrational", a: 2, want: 1.4142135623730951},
		{name: "zero", a: 0, want: 0},
		{name: "negative zero", a: negativeZero, want: 0},
		{name: "largest number", a: math.MaxFloat64, want: 1.3407807929942596e154},
		{name: "negative", a: -4, wantErr: ErrNegativeSquareRoot},
	})
}

func TestPercentage(t *testing.T) {
	runCases(t, Percentage, []testCase{
		{name: "simple", a: 10, b: 200, want: 20},
		{name: "exact result", a: 7, b: 100, want: 7},
		{name: "above 100", a: 150, b: 200, want: 300},
		{name: "negative percent", a: -10, b: 200, want: -20},
		{name: "negative zero", a: 0, b: -5, want: 0},
		{name: "large percent, result fits", a: 1e308, b: 10, want: 1e307},
		{name: "large value, result fits", a: 10, b: 1e308, want: 1e307},
		{name: "overflow", a: 1e308, b: 1000, wantErr: ErrOverflow},
	})
}

// Large powers can be off in the last digits, so this checks closeness, not equality.
func TestPowerPrecision(t *testing.T) {
	got, err := Power(10, 33)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got-1e33)/1e33 > 1e-14 {
		t.Errorf("got %v, want about 1e+33", got)
	}
}
