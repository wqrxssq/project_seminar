package grpcx_test

import (
	"context"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/reqid"
)

const (
	waitMethod      = "/grpcx.test.Waiter/Wait"
	panicMethod     = "/grpcx.test.Panicker/Boom"
	echoIDMethod    = "/grpcx.test.EchoID/Echo"
	echoTraceMethod = "/grpcx.test.EchoTrace/Echo"
)

func TestRunServesHealthAndStops(t *testing.T) {
	t.Parallel()
	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- grpcx.Run(ctx, slog.New(slog.DiscardHandler), grpcx.Config{Addr: addr})
	}()

	require.Eventually(t, func() bool { return healthServing(t, addr) }, 5*time.Second, 20*time.Millisecond)

	cancel()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("server did not stop")
	}
	assert.False(t, healthServing(t, addr))
}

func TestShutdownLetsInFlightRPCFinish(t *testing.T) {
	t.Parallel()
	addr := freeAddr(t)
	started := make(chan struct{})
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- grpcx.Run(ctx, slog.New(slog.DiscardHandler), grpcx.Config{
			Addr: addr,
			Register: func(s *grpc.Server) {
				registerWaiter(s, started)
			},
		})
	}()
	require.Eventually(t, func() bool { return healthServing(t, addr) }, 5*time.Second, 20*time.Millisecond)

	errCh := make(chan error, 1)
	go func() {
		conn, err := grpcx.Dial(addr)
		if err != nil {
			errCh <- err
			return
		}
		defer func() { _ = conn.Close() }()
		rpcCtx, rpcCancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer rpcCancel()
		err = conn.Invoke(rpcCtx, waitMethod, &emptypb.Empty{}, &emptypb.Empty{})
		errCh <- err
	}()
	<-started
	cancel()

	require.NoError(t, <-errCh)
	require.NoError(t, <-done)
}

func TestWaitReadySucceedsAfterRun(t *testing.T) {
	t.Parallel()
	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- grpcx.Run(ctx, slog.New(slog.DiscardHandler), grpcx.Config{Addr: addr})
	}()
	require.NoError(t, grpcx.WaitReady(t.Context(), addr))
	cancel()
	require.NoError(t, <-done)
}

func TestDialForwardsRequestID(t *testing.T) {
	t.Parallel()
	addr := freeAddr(t)
	got := make(chan string, 1)
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	done := make(chan error, 1)
	go func() {
		done <- grpcx.Run(ctx, slog.New(slog.DiscardHandler), grpcx.Config{
			Addr: addr,
			Register: func(s *grpc.Server) {
				registerEchoID(s, got)
			},
		})
	}()
	require.NoError(t, grpcx.WaitReady(t.Context(), addr))

	conn, err := grpcx.Dial(addr)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	rpcCtx, rpcCancel := context.WithTimeout(reqid.WithContext(t.Context(), "client-1"), time.Second)
	defer rpcCancel()
	require.NoError(t, conn.Invoke(rpcCtx, echoIDMethod, &emptypb.Empty{}, &emptypb.Empty{}))
	assert.Equal(t, "client-1", <-got)

	cancel()
	require.NoError(t, <-done)
}

func TestServerGeneratesRequestIDWhenMissing(t *testing.T) {
	t.Parallel()
	addr := freeAddr(t)
	got := make(chan string, 1)
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	done := make(chan error, 1)
	go func() {
		done <- grpcx.Run(ctx, slog.New(slog.DiscardHandler), grpcx.Config{
			Addr: addr,
			Register: func(s *grpc.Server) {
				registerEchoID(s, got)
			},
		})
	}()
	require.NoError(t, grpcx.WaitReady(t.Context(), addr))

	conn, err := grpcx.Dial(addr)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	rpcCtx, rpcCancel := context.WithTimeout(t.Context(), time.Second)
	defer rpcCancel()
	require.NoError(t, conn.Invoke(rpcCtx, echoIDMethod, &emptypb.Empty{}, &emptypb.Empty{}))
	assert.True(t, reqid.Valid(<-got))

	cancel()
	require.NoError(t, <-done)
}

func TestClientAndServerShareTrace(t *testing.T) {
	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(sr), sdktrace.WithSampler(sdktrace.AlwaysSample()))
	prev := otel.GetTracerProvider()
	prevProp := otel.GetTextMapPropagator()
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	t.Cleanup(func() {
		_ = tp.Shutdown(context.Background())
		otel.SetTracerProvider(prev)
		otel.SetTextMapPropagator(prevProp)
	})

	addr := freeAddr(t)
	got := make(chan string, 1)
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	done := make(chan error, 1)
	go func() {
		done <- grpcx.Run(ctx, slog.New(slog.DiscardHandler), grpcx.Config{
			Addr: addr,
			Register: func(s *grpc.Server) {
				registerEchoTrace(s, got)
			},
		})
	}()
	require.NoError(t, grpcx.WaitReady(t.Context(), addr))

	conn, err := grpcx.Dial(addr)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	rpcCtx, rpcCancel := context.WithTimeout(t.Context(), time.Second)
	defer rpcCancel()
	require.NoError(t, conn.Invoke(rpcCtx, echoTraceMethod, &emptypb.Empty{}, &emptypb.Empty{}))
	serverTrace := <-got
	require.NotEmpty(t, serverTrace)

	require.Eventually(t, func() bool { return len(sr.Ended()) >= 2 }, 2*time.Second, 10*time.Millisecond)
	var traces []string
	for _, span := range sr.Ended() {
		traces = append(traces, span.SpanContext().TraceID().String())
	}
	assert.Contains(t, traces, serverTrace)
	for _, id := range traces {
		assert.Equal(t, serverTrace, id)
	}

	cancel()
	require.NoError(t, <-done)
}

func TestPanicBecomesInternal(t *testing.T) {
	t.Parallel()
	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	done := make(chan error, 1)
	go func() {
		done <- grpcx.Run(ctx, slog.New(slog.DiscardHandler), grpcx.Config{
			Addr: addr,
			Register: func(s *grpc.Server) {
				registerPanic(s)
			},
		})
	}()
	require.Eventually(t, func() bool { return healthServing(t, addr) }, 5*time.Second, 20*time.Millisecond)

	conn, err := grpcx.Dial(addr)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	rpcCtx, rpcCancel := context.WithTimeout(t.Context(), time.Second)
	defer rpcCancel()
	err = conn.Invoke(rpcCtx, panicMethod, &emptypb.Empty{}, &emptypb.Empty{})
	require.Error(t, err)
	assert.Equal(t, codes.Internal, status.Code(err))
	assert.NotContains(t, err.Error(), "boom")

	cancel()
	require.NoError(t, <-done)
}

func healthServing(t *testing.T, addr string) bool {
	t.Helper()
	conn, err := grpcx.Dial(addr)
	if err != nil {
		return false
	}
	defer func() { _ = conn.Close() }()
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	resp, err := grpc_health_v1.NewHealthClient(conn).Check(ctx, &grpc_health_v1.HealthCheckRequest{})
	return err == nil && resp.GetStatus() == grpc_health_v1.HealthCheckResponse_SERVING
}

func freeAddr(t *testing.T) string {
	t.Helper()
	var lc net.ListenConfig
	l, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := l.Addr().String()
	require.NoError(t, l.Close())
	return addr
}

func registerWaiter(s *grpc.Server, started chan struct{}) {
	s.RegisterService(&grpc.ServiceDesc{
		ServiceName: "grpcx.test.Waiter",
		HandlerType: (*any)(nil),
		Methods: []grpc.MethodDesc{{
			MethodName: "Wait",
			Handler: func(_ any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
				in := new(emptypb.Empty)
				if err := dec(in); err != nil {
					return nil, err
				}
				if interceptor == nil {
					return wait(ctx, started)
				}
				info := &grpc.UnaryServerInfo{FullMethod: waitMethod}
				return interceptor(ctx, in, info, func(ctx context.Context, _ any) (any, error) {
					return wait(ctx, started)
				})
			},
		}},
	}, struct{}{})
}

func registerPanic(s *grpc.Server) {
	s.RegisterService(&grpc.ServiceDesc{
		ServiceName: "grpcx.test.Panicker",
		HandlerType: (*any)(nil),
		Methods: []grpc.MethodDesc{{
			MethodName: "Boom",
			Handler: func(_ any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
				in := new(emptypb.Empty)
				if err := dec(in); err != nil {
					return nil, err
				}
				handler := func(context.Context, any) (any, error) {
					panic("boom")
				}
				if interceptor == nil {
					return handler(ctx, in)
				}
				info := &grpc.UnaryServerInfo{FullMethod: panicMethod}
				return interceptor(ctx, in, info, handler)
			},
		}},
	}, struct{}{})
}

func registerEchoTrace(s *grpc.Server, got chan<- string) {
	s.RegisterService(&grpc.ServiceDesc{
		ServiceName: "grpcx.test.EchoTrace",
		HandlerType: (*any)(nil),
		Methods: []grpc.MethodDesc{{
			MethodName: "Echo",
			Handler: func(_ any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
				in := new(emptypb.Empty)
				if err := dec(in); err != nil {
					return nil, err
				}
				handler := func(ctx context.Context, _ any) (any, error) {
					got <- trace.SpanContextFromContext(ctx).TraceID().String()
					return &emptypb.Empty{}, nil
				}
				if interceptor == nil {
					return handler(ctx, in)
				}
				info := &grpc.UnaryServerInfo{FullMethod: echoTraceMethod}
				return interceptor(ctx, in, info, handler)
			},
		}},
	}, struct{}{})
}

func registerEchoID(s *grpc.Server, got chan<- string) {
	s.RegisterService(&grpc.ServiceDesc{
		ServiceName: "grpcx.test.EchoID",
		HandlerType: (*any)(nil),
		Methods: []grpc.MethodDesc{{
			MethodName: "Echo",
			Handler: func(_ any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
				in := new(emptypb.Empty)
				if err := dec(in); err != nil {
					return nil, err
				}
				handler := func(ctx context.Context, _ any) (any, error) {
					got <- reqid.FromContext(ctx)
					return &emptypb.Empty{}, nil
				}
				if interceptor == nil {
					return handler(ctx, in)
				}
				info := &grpc.UnaryServerInfo{FullMethod: echoIDMethod}
				return interceptor(ctx, in, info, handler)
			},
		}},
	}, struct{}{})
}

func wait(ctx context.Context, started chan struct{}) (*emptypb.Empty, error) {
	close(started)
	select {
	case <-time.After(300 * time.Millisecond):
		return &emptypb.Empty{}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
