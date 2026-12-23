package grpcserver_test

import (
	"context"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/adapters/grpcserver"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/adapters/storefake"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
	billingv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/billing/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
)

const userID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"

func TestGetEntitlementAndPurchase(t *testing.T) {
	t.Parallel()
	client := start(t, fakeMembership{})

	got, err := client.GetEntitlement(rpcCtx(t), &billingv1.GetEntitlementRequest{UserId: userID})
	require.NoError(t, err)
	assert.Equal(t, "base", got.GetEntitlement().GetPlan())
	assert.Equal(t, int32(1), got.GetEntitlement().GetApartmentLimit())
	assert.Equal(t, int32(domain.MonthlyPriceRUB), got.GetEntitlement().GetMonthlyPriceRub())

	bought, err := client.SubmitPurchase(rpcCtx(t), &billingv1.SubmitPurchaseRequest{
		UserId:  userID,
		Store:   "app_store",
		Receipt: "ok:grpc",
	})
	require.NoError(t, err)
	assert.Equal(t, "premium", bought.GetEntitlement().GetPlan())
	assert.Equal(t, int32(5), bought.GetEntitlement().GetApartmentLimit())

	_, err = client.SubmitPurchase(rpcCtx(t), &billingv1.SubmitPurchaseRequest{
		UserId:  userID,
		Store:   "app_store",
		Receipt: "ok:grpc",
	})
	require.Error(t, err)
	assert.Equal(t, codes.AlreadyExists, status.Code(err))
}

func TestSubmitPurchaseTenantRefused(t *testing.T) {
	t.Parallel()
	apartmentID := "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	parsedApt, err := domain.ParseApartmentID(apartmentID)
	require.NoError(t, err)
	parsedUser, err := domain.ParseUserID(userID)
	require.NoError(t, err)
	client := start(t, fakeMembership{
		occupancy: map[domain.UserID][]domain.Occupancy{
			parsedUser: {{ApartmentID: parsedApt, Role: domain.RoleTenant}},
		},
		members: map[domain.ApartmentID][]domain.Member{
			parsedApt: {{Role: domain.RoleLandlord}, {Role: domain.RoleTenant}},
		},
	})

	_, err = client.SubmitPurchase(rpcCtx(t), &billingv1.SubmitPurchaseRequest{
		UserId:  userID,
		Store:   "google_play",
		Receipt: "ok:blocked",
	})
	require.Error(t, err)
	assert.Equal(t, codes.PermissionDenied, status.Code(err))
}

func start(t *testing.T, members fakeMembership) billingv1.BillingServiceClient {
	t.Helper()
	store := newMemStore()
	logger := slog.New(slog.DiscardHandler)
	api := grpcserver.NewServer(
		app.NewGetEntitlement(store),
		app.NewSubmitPurchase(store, passthroughTx{}, storefake.New(), members),
		app.NewApartmentLimit(store),
		app.NewHasPremium(store),
		logger,
	)

	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- grpcx.Run(ctx, logger, grpcx.Config{Addr: addr, Register: grpcserver.Bind(api)})
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})

	conn, err := grpcx.Dial(addr)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	return billingv1.NewBillingServiceClient(conn)
}

func rpcCtx(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	return addr
}

type passthroughTx struct{}

func (passthroughTx) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type memStore struct {
	plans    map[domain.UserID]domain.Plan
	receipts map[string]struct{}
}

func newMemStore() *memStore {
	return &memStore{plans: make(map[domain.UserID]domain.Plan), receipts: make(map[string]struct{})}
}

func (s *memStore) GetPlan(_ context.Context, userID domain.UserID) (domain.Plan, error) {
	plan, ok := s.plans[userID]
	if !ok {
		return "", app.ErrNotFound
	}
	return plan, nil
}

func (s *memStore) GrantPremium(_ context.Context, userID domain.UserID, store domain.Store, receipt string) error {
	key := string(store) + "\x00" + receipt
	if _, used := s.receipts[key]; used {
		return domain.ErrReceiptUsed
	}
	s.receipts[key] = struct{}{}
	s.plans[userID] = domain.PlanPremium
	return nil
}

type fakeMembership struct {
	occupancy map[domain.UserID][]domain.Occupancy
	members   map[domain.ApartmentID][]domain.Member
}

func (m fakeMembership) ListUserApartments(_ context.Context, userID domain.UserID) ([]domain.Occupancy, error) {
	return m.occupancy[userID], nil
}

func (m fakeMembership) ListMembers(_ context.Context, apartmentID domain.ApartmentID) ([]domain.Member, error) {
	return m.members[apartmentID], nil
}
