package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNewHandler(t *testing.T) {
	staticDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(staticDir, "index.html"), []byte("page"), 0o644); err != nil {
		t.Fatal(err)
	}
	const apiNotFound = `{"error":{"code":"not_found","message":"This endpoint does not exist."}}`
	const apiWrongMethod = `{"error":{"code":"method_not_allowed","message":"This endpoint only accepts POST."}}`

	tests := []struct {
		name, staticDir, method, path string
		wantStatus                    int
		wantBody                      string
	}{
		{"page", staticDir, "GET", "/", 200, "page"},
		{"unknown path", staticDir, "GET", "/nope", 404, "404 page not found"},
		{"calculation", staticDir, "POST", "/api/v1/add", 200, `{"result":3}`},
		{"unknown API path", staticDir, "GET", "/api/nope", 404, apiNotFound},
		{"API root", staticDir, "GET", "/api/", 404, apiNotFound},
		{"API wrong method", staticDir, "GET", "/api/v1/add", 405, apiWrongMethod},

		{"no static dir: page", "", "GET", "/", 404, "404 page not found"},
		{"no static dir: calculation", "", "POST", "/api/v1/add", 200, `{"result":3}`},
		{"no static dir: unknown API path", "", "GET", "/api/nope", 404, apiNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(tt.method, tt.path, strings.NewReader(`{"a": 1, "b": 2}`))
			newHandler(tt.staticDir).ServeHTTP(response, request)
			if response.Code != tt.wantStatus {
				t.Errorf("got status %d, want %d", response.Code, tt.wantStatus)
			}
			if got := strings.TrimSpace(response.Body.String()); got != tt.wantBody {
				t.Errorf("got body %q, want %q", got, tt.wantBody)
			}
		})
	}
}

func TestServeFinishesRequestsInProgress(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	started, finish := make(chan struct{}), make(chan struct{})
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-finish
		io.WriteString(w, "done")
	})

	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	stopped := make(chan error, 1)
	go func() { stopped <- serve(ctx, listener, handler) }()

	body := make(chan string, 1)
	go func() {
		response, err := http.Get("http://" + listener.Addr().String())
		if err != nil {
			body <- err.Error()
			return
		}
		defer response.Body.Close()
		content, _ := io.ReadAll(response.Body)
		body <- string(content)
	}()

	<-started
	stop()
	select {
	case err := <-stopped:
		t.Fatalf("stopped with a request in progress: %v", err)
	case <-time.After(100 * time.Millisecond):
	}

	close(finish)
	if got := <-body; got != "done" {
		t.Errorf("got response %q, want done", got)
	}
	if err := <-stopped; err != nil {
		t.Errorf("got error %v, want a clean stop", err)
	}
}

func TestServeDoesNotWaitForeverForAClient(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	stopped := make(chan error, 1)
	started := make(chan struct{})
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		io.ReadAll(r.Body)
	})
	go func() { stopped <- serve(ctx, listener, handler) }()

	// The client announces a body but never sends it.
	client, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	io.WriteString(client, "POST /api/v1/add HTTP/1.1\r\nHost: localhost\r\nContent-Length: 16\r\n\r\n")

	<-started
	stop()
	select {
	case err := <-stopped:
		if err != nil {
			t.Errorf("got error %v, want a clean stop", err)
		}
	case <-time.After(shutdownTimeout + time.Second):
		t.Error("still waiting for the client")
	}
}

func TestServeReturnsListenerError(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	listener.Close()
	if err := serve(context.Background(), listener, http.NotFoundHandler()); err == nil {
		t.Error("got no error from a closed listener")
	}
}
