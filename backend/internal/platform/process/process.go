// Package process is the shared main(): JSON logs, production profile
// checks, signal-driven shutdown, and the healthcheck subcommand that
// Docker calls.
package process

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/httpserver"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/profile"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/telemetry"
)

// RunFunc runs a service until ctx is cancelled.
type RunFunc func(ctx context.Context, logger *slog.Logger) error

// Main never returns. It exits 1 when run fails.
func Main(service string, run RunFunc) {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		if err := httpserver.Probe(context.Background(), httpserver.ListenAddr()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", service)
	if err := profile.Check(); err != nil {
		logger.ErrorContext(context.Background(), "config", "err", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	shutdown, err := telemetry.Setup(ctx, service)
	if err != nil {
		stop()
		logger.ErrorContext(ctx, "telemetry", "err", err)
		os.Exit(1)
	}
	logger = telemetry.WrapLogger(logger)

	logger.InfoContext(ctx, "starting")
	err = run(ctx, logger)
	stop()

	flushCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	_ = shutdown(flushCtx)
	cancel()

	if err != nil {
		logger.ErrorContext(ctx, "exited", "err", err)
		os.Exit(1)
	}
}

// PingOnly runs a service that has no domain routes yet.
func PingOnly(service string) RunFunc {
	return func(ctx context.Context, logger *slog.Logger) error {
		return httpserver.Run(ctx, logger, httpserver.Config{Service: service, Addr: httpserver.ListenAddr()})
	}
}
