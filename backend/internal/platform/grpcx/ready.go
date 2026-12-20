package grpcx

import (
	"context"
	"fmt"
	"net"
	"time"

	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

// WaitReady blocks until the health service on addr reports SERVING.
// addr may use an empty host (":9090"); the probe then dials 127.0.0.1.
func WaitReady(ctx context.Context, addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("parse grpc addr %q: %w", addr, err)
	}
	if host == "" {
		host = "127.0.0.1"
	}
	conn, err := Dial(net.JoinHostPort(host, port))
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()

	deadline := time.Now().Add(5 * time.Second)
	for {
		checkCtx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
		_, err := healthpb.NewHealthClient(conn).Check(checkCtx, &healthpb.HealthCheckRequest{})
		cancel()
		if err == nil {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("grpc health: %w", err)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait grpc: %w", ctx.Err())
		case <-time.After(20 * time.Millisecond):
		}
	}
}
