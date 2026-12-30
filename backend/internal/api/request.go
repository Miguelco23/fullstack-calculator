package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strconv"
)

const maxBodyBytes = 1024

// decodeOperands reads the named operands from the JSON body, in the order of fields.
//
// It decodes to raw fields instead of a struct because encoding/json matches
// struct fields case-insensitively and has no typed error for unknown fields.
func decodeOperands(w http.ResponseWriter, r *http.Request, fields []string) ([]float64, *apiError) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return nil, errBodyTooLarge
		}
		return nil, errInvalidJSON
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		if _, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
			return nil, errBodyNotObject
		}
		return nil, errInvalidJSON
	}

	for name := range raw {
		if !slices.Contains(fields, name) {
			return nil, errUnknownField(name)
		}
	}

	operands := make([]float64, len(fields))
	for i, name := range fields {
		operand, apiErr := parseOperand(name, raw[name])
		if apiErr != nil {
			return nil, apiErr
		}
		operands[i] = operand
	}
	return operands, nil
}

// parseOperand converts a raw JSON value, already known to be valid JSON, to a number.
func parseOperand(name string, raw json.RawMessage) (float64, *apiError) {
	if raw == nil || string(raw) == "null" {
		return 0, errMissingOperand(name)
	}
	// Only JSON numbers start with a digit or a minus sign.
	if first := raw[0]; first != '-' && (first < '0' || first > '9') {
		return 0, errInvalidType(name)
	}
	number, err := strconv.ParseFloat(string(raw), 64)
	if err != nil {
		// A valid JSON number can only fail by being out of range.
		return 0, errNumberOutOfRange(name)
	}
	return number, nil
}
