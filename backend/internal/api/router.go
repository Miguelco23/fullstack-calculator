// Package api exposes the calculator over HTTP. The contract is in docs/api.md.
package api

import (
	"net/http"

	"fullstack-calculator/backend/internal/calculator"
)

// route is one operation: its operands are the body fields, in the order calculate takes them.
type route struct {
	path      string
	fields    []string
	calculate func(operands []float64) (float64, error)
}

var routes = []route{
	{"/api/v1/add", []string{"a", "b"}, binary(calculator.Add)},
	{"/api/v1/subtract", []string{"a", "b"}, binary(calculator.Subtract)},
	{"/api/v1/multiply", []string{"a", "b"}, binary(calculator.Multiply)},
	{"/api/v1/divide", []string{"a", "b"}, binary(calculator.Divide)},
	{"/api/v1/power", []string{"a", "b"}, binary(calculator.Power)},
	{"/api/v1/sqrt", []string{"value"}, unary(calculator.Sqrt)},
	{"/api/v1/percentage", []string{"percent", "value"}, binary(calculator.Percentage)},
}

func unary(operation func(float64) (float64, error)) func([]float64) (float64, error) {
	return func(operands []float64) (float64, error) { return operation(operands[0]) }
}

func binary(operation func(a, b float64) (float64, error)) func([]float64) (float64, error) {
	return func(operands []float64) (float64, error) { return operation(operands[0], operands[1]) }
}

// NewRouter returns the handler for every path under /api/.
func NewRouter() http.Handler {
	mux := http.NewServeMux()
	for _, rt := range routes {
		mux.HandleFunc("POST "+rt.path, rt.handle)
		// Without this, the /api/ catch-all would answer other methods with 404.
		mux.HandleFunc(rt.path, handleMethodNotAllowed)
	}
	mux.HandleFunc("/api/", handleNotFound)
	return mux
}

func (rt route) handle(w http.ResponseWriter, r *http.Request) {
	operands, apiErr := decodeOperands(w, r, rt.fields)
	if apiErr != nil {
		writeError(w, apiErr)
		return
	}
	result, err := rt.calculate(operands)
	if err != nil {
		writeError(w, calculatorErrors[err])
		return
	}
	writeResult(w, result)
}

func handleMethodNotAllowed(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Allow", http.MethodPost)
	writeError(w, errMethodNotAllowed)
}

func handleNotFound(w http.ResponseWriter, _ *http.Request) {
	writeError(w, errNotFound)
}
