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
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/billinggrpc"
	billingv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/billing/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
)

type stubBilling struct {
	billingv1.UnimplementedBillingServiceServer
	purchase codes.Code
	notify   codes.Code
}

func (stubBilling) GetEntitlement(context.Context, *billingv1.GetEntitlementRequest) (*billingv1.GetEntitlementResponse, error) {
	return &billingv1.GetEntitlementResponse{
		Entitlement: &billingv1.Entitlement{Plan: "base", ApartmentLimit: 1, MonthlyPriceRub: 299},
	}, nil
}

func (s stubBilling) ApplyStoreNotification(context.Context, *billingv1.ApplyStoreNotificationRequest) (*billingv1.ApplyStoreNotificationResponse, error) {
	if s.notify != codes.OK {
		return nil, status.Error(s.notify, "mapped")
	}
	return &billingv1.ApplyStoreNotificationResponse{}, nil
}

func (s stubBilling) SubmitPurchase(_ context.Context, req *billingv1.SubmitPurchaseRequest) (*billingv1.SubmitPurchaseResponse, error) {
	if s.purchase != codes.OK {
		return nil, status.Error(s.purchase, "mapped")
	}
	if req.GetReceipt() == "refuse:one" {
		return &billingv1.SubmitPurchaseResponse{
			Entitlement: &billingv1.Entitlement{Plan: "base", ApartmentLimit: 1, MonthlyPriceRub: 299},
		}, nil
	}
	return &billingv1.SubmitPurchaseResponse{
		Entitlement: &billingv1.Entitlement{Plan: "premium", ApartmentLimit: 5, MonthlyPriceRub: 299},
	}, nil
}

func TestClientReadsEntitlementAndMapsPurchaseErrors(t *testing.T) {
	t.Parallel()
	client := start(t, stubBilling{})

	got, err := client.GetEntitlement(rpcCtx(t), "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb")
	require.NoError(t, err)
	assert.Equal(t, "base", got.Plan)
	assert.Equal(t, 1, got.ApartmentLimit)
	assert.Equal(t, 299, got.MonthlyPriceRUB)

	bought, err := client.SubmitPurchase(rpcCtx(t), "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "app_store", "ok:one")
	require.NoError(t, err)
	assert.Equal(t, "premium", bought.Plan)
	assert.Equal(t, 5, bought.ApartmentLimit)

	refused, err := client.SubmitPurchase(rpcCtx(t), "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "google_play", "refuse:one")
	require.NoError(t, err)
	assert.Equal(t, "base", refused.Plan)

	client = start(t, stubBilling{purchase: codes.InvalidArgument})
	_, err = client.SubmitPurchase(rpcCtx(t), "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "app_store", "")
	require.ErrorIs(t, err, billinggrpc.ErrInvalidArgument)

	client = start(t, stubBilling{purchase: codes.PermissionDenied})
	_, err = client.SubmitPurchase(rpcCtx(t), "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "app_store", "ok:tenant")
	require.ErrorIs(t, err, billinggrpc.ErrTenantCannotPurchase)

	client = start(t, stubBilling{purchase: codes.AlreadyExists})
	_, err = client.SubmitPurchase(rpcCtx(t), "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "app_store", "ok:used")
	require.ErrorIs(t, err, billinggrpc.ErrReceiptUsed)

	client = start(t, stubBilling{purchase: codes.Unavailable})
	_, err = client.SubmitPurchase(rpcCtx(t), "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "app_store", "ok:down")
	require.ErrorIs(t, err, billinggrpc.ErrStoreUnavailable)

	client = start(t, stubBilling{})
	err = client.ApplyStoreNotification(rpcCtx(t), "app_store", []byte(`{"signedPayload":"{}"}`), "secret", "")
	require.NoError(t, err)

	client = start(t, stubBilling{notify: codes.Unauthenticated})
	err = client.ApplyStoreNotification(rpcCtx(t), "app_store", []byte(`{"signedPayload":"{}"}`), "", "")
	require.ErrorIs(t, err, billinggrpc.ErrNotifyUnauthorized)

	client = start(t, stubBilling{notify: codes.InvalidArgument})
	err = client.ApplyStoreNotification(rpcCtx(t), "app_store", []byte(`{}`), "secret", "")
	require.ErrorIs(t, err, billinggrpc.ErrInvalidArgument)

	client = start(t, stubBilling{notify: codes.Unavailable})
	err = client.ApplyStoreNotification(rpcCtx(t), "google_play", []byte(`{}`), "secret", "")
	require.ErrorIs(t, err, billinggrpc.ErrStoreUnavailable)
}

func start(t *testing.T, stub stubBilling) *billinggrpc.Client {
	t.Helper()
	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- grpcx.Run(ctx, slog.New(slog.DiscardHandler), grpcx.Config{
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
	client := billinggrpc.New(conn)
	require.Eventually(t, func() bool {
		_, err := client.GetEntitlement(rpcCtx(t), "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb")
		return err == nil
	}, 5*time.Second, 20*time.Millisecond)
	return client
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
	l, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := l.Addr().String()
	require.NoError(t, l.Close())
	return addr
}
