// 09-shutdown/go: GRACEFUL shutdown — finish in-flight requests, then exit cleanly.
//
// Why it matters: when Kubernetes/systemd stops your app it sends SIGTERM. If you
// exit instantly you cut off requests mid-response and drop connections. Graceful
// shutdown means: stop ACCEPTING new requests, let the ones already running finish
// (up to a deadline), close resources, then exit 0.
//
// The Go pattern, all stdlib:
//   - signal.NotifyContext: a context that's CANCELLED on SIGINT/SIGTERM.
//   - srv.ListenAndServe runs in a goroutine so main can wait on that context.
//   - srv.Shutdown(ctx): stops new conns, waits for active ones until ctx times out.
//   - Server timeouts (Read/Write/Idle): defense against slow/stuck clients.
//
// Run:  go run ./09-shutdown/go   then press Ctrl+C and watch it drain.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("pong"))
	})
	// A deliberately slow handler so you can see in-flight requests being drained.
	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(5 * time.Second):
			w.Write([]byte("done"))
		case <-r.Context().Done(): // client/server cancelled -> stop work
			return
		}
	})

	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
		// Always set timeouts in prod: an open connection that never sends/reads
		// otherwise ties up a goroutine forever.
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// ctx is cancelled the moment SIGINT/SIGTERM arrives.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Println("listening on :8080")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("serve: %v", err)
		}
	}()

	<-ctx.Done() // block until a shutdown signal
	log.Println("shutting down…")

	// Give in-flight requests up to 10s to finish; then force-close.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("graceful shutdown failed: %v", err)
	}
	log.Println("stopped cleanly")
}
