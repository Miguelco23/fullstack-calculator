package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"fullstack-calculator/backend/internal/calculator"
)

type apiError struct {
	status  int
	Code    string `json:"code"`
	Message string `json:"message"`
}

var (
	errInvalidJSON      = &apiError{http.StatusBadRequest, "invalid_json", "The request body must be a single valid JSON object."}
	errBodyNotObject    = &apiError{http.StatusBadRequest, "invalid_type", "The request body must be a JSON object."}
	errNotFound         = &apiError{http.StatusNotFound, "not_found", "This endpoint does not exist."}
	errMethodNotAllowed = &apiError{http.StatusMethodNotAllowed, "method_not_allowed", "This endpoint only accepts POST."}
	errBodyTooLarge     = &apiError{http.StatusRequestEntityTooLarge, "body_too_large", fmt.Sprintf("The request body must be at most %d bytes.", maxBodyBytes)}
)

func errUnknownField(name string) *apiError {
	return &apiError{http.StatusBadRequest, "unknown_field", fmt.Sprintf("Unknown field %q.", name)}
}

func errMissingOperand(name string) *apiError {
	return &apiError{http.StatusBadRequest, "missing_operand", fmt.Sprintf("%q is required.", name)}
}

func errInvalidType(name string) *apiError {
	return &apiError{http.StatusBadRequest, "invalid_type", fmt.Sprintf("%q must be a number.", name)}
}

func errNumberOutOfRange(name string) *apiError {
	return &apiError{http.StatusBadRequest, "number_out_of_range", fmt.Sprintf("%q is too large.", name)}
}

// calculatorErrors must have an entry for every error the calculator returns.
var calculatorErrors = map[error]*apiError{
	calculator.ErrDivisionByZero:     {http.StatusUnprocessableEntity, "division_by_zero", "Cannot divide by zero."},
	calculator.ErrNegativeSquareRoot: {http.StatusUnprocessableEntity, "negative_square_root", "Cannot take the square root of a negative number."},
	calculator.ErrUndefinedPower:     {http.StatusUnprocessableEntity, "undefined_power", "This power has no real result."},
	calculator.ErrOverflow:           {http.StatusUnprocessableEntity, "overflow", "The result is too large."},
}

func writeResult(w http.ResponseWriter, result float64) {
	writeJSON(w, http.StatusOK, map[string]float64{"result": result})
}

func writeError(w http.ResponseWriter, err *apiError) {
	writeJSON(w, err.status, map[string]*apiError{"error": err})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// The status is already sent, so a failed write cannot be reported to the client.
	_ = json.NewEncoder(w).Encode(body)
}
