package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"
)

func send(method, path string, body io.Reader) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	NewRouter().ServeHTTP(recorder, httptest.NewRequest(method, path, body))
	return recorder
}

func assertResult(t *testing.T, response *httptest.ResponseRecorder, wantBody string) {
	t.Helper()
	if response.Code != http.StatusOK {
		t.Errorf("got status %d, want 200", response.Code)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("got Content-Type %q, want application/json", got)
	}
	// Compared as text, so "-0" does not pass as "0".
	if got := strings.TrimSpace(response.Body.String()); got != wantBody {
		t.Errorf("got body %s, want %s", got, wantBody)
	}
}

func assertError(t *testing.T, response *httptest.ResponseRecorder, wantStatus int, wantCode string) {
	t.Helper()
	if response.Code != wantStatus {
		t.Errorf("got status %d, want %d", response.Code, wantStatus)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("got Content-Type %q, want application/json", got)
	}
	var body struct {
		Error struct{ Code, Message string }
	}
	decoder := json.NewDecoder(response.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		t.Fatalf("invalid error body: %v", err)
	}
	if body.Error.Code != wantCode {
		t.Errorf("got code %q, want %q", body.Error.Code, wantCode)
	}
	if body.Error.Message == "" {
		t.Error("got an empty message")
	}
}

func TestResults(t *testing.T) {
	tests := []struct {
		name, path, body, want string
	}{
		{"add", "/api/v1/add", `{"a": 0.1, "b": 0.2}`, `{"result":0.30000000000000004}`},
		{"subtract", "/api/v1/subtract", `{"a": 5, "b": 8}`, `{"result":-3}`},
		{"multiply", "/api/v1/multiply", `{"a": 6, "b": 7}`, `{"result":42}`},
		{"divide", "/api/v1/divide", `{"a": 10, "b": 4}`, `{"result":2.5}`},
		{"power", "/api/v1/power", `{"a": 2, "b": 10}`, `{"result":1024}`},
		{"sqrt", "/api/v1/sqrt", `{"value": 2}`, `{"result":1.4142135623730951}`},
		{"percentage", "/api/v1/percentage", `{"percent": 10, "value": 200}`, `{"result":20}`},

		{"zero to zero", "/api/v1/power", `{"a": 0, "b": 0}`, `{"result":1}`},
		{"negative percent", "/api/v1/percentage", `{"percent": -10, "value": 200}`, `{"result":-20}`},
		{"percent above 100", "/api/v1/percentage", `{"percent": 150, "value": 200}`, `{"result":300}`},
		{"zero is a valid operand", "/api/v1/add", `{"a": 0, "b": 0}`, `{"result":0}`},
		{"last duplicate wins", "/api/v1/add", `{"a": 1, "a": 5, "b": 2}`, `{"result":7}`},
		{"whitespace around the object", "/api/v1/add", " \n{\"a\": 1, \"b\": 2}\n ", `{"result":3}`},
		{"integer above 2^53", "/api/v1/add", `{"a": 9007199254740993, "b": 0}`, `{"result":9007199254740992}`},
		{"operand underflow", "/api/v1/add", `{"a": 1e-999, "b": 0}`, `{"result":0}`},
		{"result underflow", "/api/v1/multiply", `{"a": 1e-200, "b": 1e-200}`, `{"result":0}`},
		{"no negative zero", "/api/v1/multiply", `{"a": 0, "b": -5}`, `{"result":0}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertResult(t, send(http.MethodPost, tt.path, strings.NewReader(tt.body)), tt.want)
		})
	}
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name, path, body string
		wantStatus       int
		wantCode         string
	}{
		{"truncated JSON", "/api/v1/add", `{"a": 1,`, 400, "invalid_json"},
		{"empty body", "/api/v1/add", ``, 400, "invalid_json"},
		{"extra data", "/api/v1/add", `{"a": 1, "b": 2} {}`, 400, "invalid_json"},
		{"string operand", "/api/v1/add", `{"a": "1", "b": 2}`, 400, "invalid_type"},
		{"boolean operand", "/api/v1/add", `{"a": true, "b": 2}`, 400, "invalid_type"},
		{"array body", "/api/v1/add", `[1, 2]`, 400, "invalid_type"},
		{"unknown field", "/api/v1/add", `{"a": 1, "b": 2, "c": 3}`, 400, "unknown_field"},
		{"wrong case field", "/api/v1/add", `{"A": 1, "b": 2}`, 400, "unknown_field"},
		{"field of another operation", "/api/v1/sqrt", `{"a": 4}`, 400, "unknown_field"},
		{"missing operand", "/api/v1/add", `{"a": 1}`, 400, "missing_operand"},
		{"null operand", "/api/v1/add", `{"a": 1, "b": null}`, 400, "missing_operand"},
		{"null body", "/api/v1/add", `null`, 400, "missing_operand"},
		{"missing sqrt operand", "/api/v1/sqrt", `{}`, 400, "missing_operand"},
		{"missing percentage operand", "/api/v1/percentage", `{"percent": 10}`, 400, "missing_operand"},
		{"operand out of range", "/api/v1/add", `{"a": 1e999, "b": 2}`, 400, "number_out_of_range"},
		{"unknown path", "/api/v1/modulo", `{"a": 1, "b": 2}`, 404, "not_found"},
		{"division by zero", "/api/v1/divide", `{"a": 1, "b": 0}`, 422, "division_by_zero"},
		{"zero by zero", "/api/v1/divide", `{"a": 0, "b": 0}`, 422, "division_by_zero"},
		{"negative square root", "/api/v1/sqrt", `{"value": -4}`, 422, "negative_square_root"},
		{"zero to a negative power", "/api/v1/power", `{"a": 0, "b": -1}`, 422, "undefined_power"},
		{"negative to a fractional power", "/api/v1/power", `{"a": -8, "b": 0.5}`, 422, "undefined_power"},
		{"overflow", "/api/v1/multiply", `{"a": 1e308, "b": 10}`, 422, "overflow"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertError(t, send(http.MethodPost, tt.path, strings.NewReader(tt.body)), tt.wantStatus, tt.wantCode)
		})
	}
}

func TestMethodNotAllowed(t *testing.T) {
	for _, rt := range routes {
		t.Run(rt.path, func(t *testing.T) {
			response := send(http.MethodGet, rt.path, nil)
			assertError(t, response, http.StatusMethodNotAllowed, "method_not_allowed")
			if got := response.Header().Get("Allow"); got != "POST" {
				t.Errorf("got Allow %q, want POST", got)
			}
		})
	}
}

func TestBodyLimit(t *testing.T) {
	const object = `{"a": 1, "b": 2}`
	bodyOfSize := func(size int) io.Reader {
		return strings.NewReader(object + strings.Repeat(" ", size-len(object)))
	}
	assertResult(t, send(http.MethodPost, "/api/v1/add", bodyOfSize(1024)), `{"result":3}`)
	assertError(t, send(http.MethodPost, "/api/v1/add", bodyOfSize(1025)), http.StatusRequestEntityTooLarge, "body_too_large")
}

func TestInterruptedBody(t *testing.T) {
	body := iotest.ErrReader(errors.New("connection lost"))
	assertError(t, send(http.MethodPost, "/api/v1/add", body), http.StatusBadRequest, "invalid_json")
}

func TestContentTypeIsNotChecked(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/v1/add", strings.NewReader(`{"a": 1, "b": 2}`))
	request.Header.Set("Content-Type", "text/plain")
	recorder := httptest.NewRecorder()
	NewRouter().ServeHTTP(recorder, request)
	assertResult(t, recorder, `{"result":3}`)
}
