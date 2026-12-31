package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestHandler(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "dist")
	writeFile(t, filepath.Join(dir, "index.html"), "<h1>Calculator</h1>")
	writeFile(t, filepath.Join(dir, "assets", "app.js"), "run()")
	writeFile(t, filepath.Join(root, "secret.txt"), "secret")
	handler := NewHandler(dir)

	tests := []struct {
		name, path      string
		wantStatus      int
		wantBody        string
		wantContentType string
	}{
		{"page", "/", 200, "<h1>Calculator</h1>", "text/html"},
		{"asset", "/assets/app.js", 200, "run()", "text/javascript"},
		{"unknown path", "/nope", 404, "404 page not found", "text/plain"},
		{"unknown asset", "/assets/nope.js", 404, "404 page not found", "text/plain"},
		{"directory", "/assets/", 404, "404 page not found", "text/plain"},
		{"directory without slash", "/assets", 404, "404 page not found", "text/plain"},
		{"path outside the directory", "/../secret.txt", 404, "404 page not found", "text/plain"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if response.Code != tt.wantStatus {
				t.Errorf("got status %d, want %d", response.Code, tt.wantStatus)
			}
			if got := strings.TrimSpace(response.Body.String()); got != tt.wantBody {
				t.Errorf("got body %q, want %q", got, tt.wantBody)
			}
			if got := response.Header().Get("Content-Type"); !strings.HasPrefix(got, tt.wantContentType) {
				t.Errorf("got Content-Type %q, want %s", got, tt.wantContentType)
			}
		})
	}
}

func TestRootIsNotListedWithoutIndex(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "app.js"), "run()")
	response := httptest.NewRecorder()
	NewHandler(dir).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))
	if response.Code != http.StatusNotFound {
		t.Errorf("got status %d, want 404", response.Code)
	}
}
