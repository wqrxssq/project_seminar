// Package httpserver is the HTTP process shared by every service: GET /ping,
// timeouts, and graceful shutdown. Domain routes are mounted by the caller.
package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/reqid"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/telemetry"
)

const defaultAddr = ":8080"

// ListenAddr returns LISTEN_ADDR, or :8080 when that variable is empty.
func ListenAddr() string {
	if addr := os.Getenv("LISTEN_ADDR"); addr != "" {
		return addr
	}
	return defaultAddr
}

// Config describes one HTTP process.
type Config struct {
	Service string
	Addr    string
	// Routes serves everything except GET /ping. Nil means ping only.
	Routes http.Handler
	// Wrap, if set, wraps the mux after request-id middleware. Gateway uses
	// it to turn ServeMux text 404/405 into JSON.
	Wrap func(http.Handler) http.Handler
}

type pingBody struct {
	Service string `json:"service"`
	Status  string `json:"status"`
}

// NewMux returns GET /ping plus the service routes.
func NewMux(service string, routes http.Handler) http.Handler {
	mux := http.NewServeMux()
	// Register /ping without a method so it wins over the "/" routes mount.
	// Otherwise POST /ping would fall through to domain routes and become 404.
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		body, err := json.Marshal(pingBody{Service: service, Status: "ok"})
		if err != nil {
			http.Error(w, "encode", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodHead {
			return
		}
		_, _ = w.Write(body)
		_, _ = w.Write([]byte("\n"))
	})
	if routes != nil {
		mux.Handle("/", routes)
	}
	return reqid.Middleware(mux)
}

// Run serves cfg until ctx is cancelled, then shuts the listener down.
func Run(ctx context.Context, logger *slog.Logger, cfg Config) error {
	handler := NewMux(cfg.Service, cfg.Routes)
	if cfg.Wrap != nil {
		handler = cfg.Wrap(handler)
	}
	handler = telemetry.HTTPHandler(cfg.Service, handler)
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.InfoContext(ctx, "http listening", "addr", cfg.Addr)
		err := srv.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		// The parent ctx is already cancelled; shutdown needs its own deadline.
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		logger.InfoContext(ctx, "http shutting down")
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
		return nil
	}
}

// Probe calls GET /ping on addr. Images are FROM scratch, so the Docker
// healthcheck runs the service binary itself instead of curl.
func Probe(ctx context.Context, addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("parse addr %q: %w", addr, err)
	}
	if host == "" {
		host = "127.0.0.1"
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+net.JoinHostPort(host, port)+"/ping", http.NoBody)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("ping: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ping: status %d", resp.StatusCode)
	}
	return nil
}
