package billinggrpc_test

import (
	"context"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"

	billingv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/billing/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/adapters/billinggrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
)

type stubBilling struct {
	billingv1.UnimplementedBillingServiceServer
	limit int32
}

func (s stubBilling) ApartmentLimit(context.Context, *billingv1.ApartmentLimitRequest) (*billingv1.ApartmentLimitResponse, error) {
	return &billingv1.ApartmentLimitResponse{ApartmentLimit: s.limit}, nil
}

func TestApartmentLimitReadsBilling(t *testing.T) {
	t.Parallel()
	client := start(t, stubBilling{limit: 5})
	userID, err := domain.ParseUserID("bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb")
	require.NoError(t, err)

	limit, err := client.ApartmentLimit(rpcCtx(t), userID)
	require.NoError(t, err)
	assert.Equal(t, 5, limit)
}

func start(t *testing.T, stub stubBilling) *billinggrpc.Client {
	t.Helper()
	logger := slog.New(slog.DiscardHandler)
	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- grpcx.Run(ctx, logger, grpcx.Config{
			Addr: addr,
			Register: func(srv *grpc.Server) {
				billingv1.RegisterBillingServiceServer(srv, stub)
			},
		})
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	conn, err := grpcx.Dial(addr)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	return billinggrpc.New(conn)
}

func rpcCtx(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func freeAddr(t *testing.T) string {
	t.Helper()
	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	return addr
}
