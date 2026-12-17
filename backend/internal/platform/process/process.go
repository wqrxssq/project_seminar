// Package process is the shared main(): JSON logs, signal-driven shutdown,
// and the healthcheck subcommand that Docker calls.
package process

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/httpserver"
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
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	logger.InfoContext(ctx, "starting")
	err := run(ctx, logger)
	stop()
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
