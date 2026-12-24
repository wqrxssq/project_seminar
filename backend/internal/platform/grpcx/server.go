// Package grpcx is the gRPC process shared by domain services: listen,
// grpc.health.v1, panic recovery, and graceful shutdown. Service
// registration is left to the caller.
package grpcx

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

const stopTimeout = 10 * time.Second

// Config describes one gRPC process.
type Config struct {
	Addr string
	// Register attaches domain services to the server. Nil is valid: the
	// process still answers health checks.
	Register func(*grpc.Server)
}

// Run serves cfg until ctx is cancelled, then drains in-flight RPCs.
func Run(ctx context.Context, logger *slog.Logger, cfg Config) error {
	var lc net.ListenConfig
	lis, err := lc.Listen(ctx, "tcp", cfg.Addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", cfg.Addr, err)
	}

	srv := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler(otelgrpc.WithFilter(traceRPC))),
		grpc.ChainUnaryInterceptor(copyRequestID, recoverUnary(logger)),
		grpc.ChainStreamInterceptor(copyRequestIDStream, recoverStream(logger)), //nolint:contextcheck // stream interceptor has no ctx argument; recover logs ss.Context()
	)
	healthSrv := health.NewServer()
	healthpb.RegisterHealthServer(srv, healthSrv)
	if cfg.Register != nil {
		cfg.Register(srv)
	}
	healthSrv.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	errCh := make(chan error, 1)
	go func() {
		logger.InfoContext(ctx, "grpc listening", "addr", lis.Addr().String())
		err := srv.Serve(lis)
		if err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		healthSrv.Shutdown()
		logger.InfoContext(ctx, "grpc shutting down")
		stopped := make(chan struct{})
		go func() {
			srv.GracefulStop()
			close(stopped)
		}()
		timer := time.NewTimer(stopTimeout)
		defer timer.Stop()
		select {
		case <-stopped:
			return nil
		case <-timer.C:
			// GracefulStop waits for handlers; a stuck RPC must not block process exit.
			srv.Stop()
			<-stopped
			return nil
		}
	}
}
