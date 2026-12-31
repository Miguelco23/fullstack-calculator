// Command backend serves the calculator API and, if STATIC_DIR is set, the built frontend.
package main

import (
	"cmp"
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"fullstack-calculator/backend/internal/api"
	"fullstack-calculator/backend/internal/web"
)

// shutdownTimeout must be shorter than the grace period of docker stop, which is only
// 3 seconds in some versions. A calculation takes milliseconds, so this is enough.
const shutdownTimeout = 2 * time.Second

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	listener, err := net.Listen("tcp", ":"+cmp.Or(os.Getenv("PORT"), "8080"))
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("listening on %s", listener.Addr())
	if err := serve(ctx, listener, newHandler(os.Getenv("STATIC_DIR"))); err != nil {
		log.Fatal(err)
	}
	log.Print("stopped")
}

// newHandler serves the API, and the files in staticDir unless it is empty.
func newHandler(staticDir string) http.Handler {
	apiRouter := api.NewRouter()
	if staticDir == "" {
		return apiRouter
	}
	mux := http.NewServeMux()
	mux.Handle("/api/", apiRouter)
	mux.Handle("/", web.NewHandler(staticDir))
	return mux
}

// serve handles requests until ctx is done, then gives the ones in progress
// shutdownTimeout to finish.
func serve(ctx context.Context, listener net.Listener, handler http.Handler) error {
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       time.Minute,
	}
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	err := server.Shutdown(shutdownCtx)
	if errors.Is(err, context.DeadlineExceeded) {
		log.Print("closing connections that did not finish in time")
		return server.Close()
	}
	return err
}
