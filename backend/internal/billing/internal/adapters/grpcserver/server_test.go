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
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/adapters/notifyfake"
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

	_, err = client.ApplyStoreNotification(rpcCtx(t), &billingv1.ApplyStoreNotificationRequest{
		Store:   "app_store",
		Payload: []byte(`{"signedPayload":"{}"}`),
	})
	require.Error(t, err)
	assert.Equal(t, codes.Unauthenticated, status.Code(err))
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
	now := frozenClock{now: time.Date(2026, 3, 15, 12, 0, 0, 0, time.UTC)}
	api := grpcserver.NewServer(
		app.NewGetEntitlement(store, now),
		app.NewSubmitPurchase(store, passthroughTx{}, storefake.New(), members, now),
		app.NewApartmentLimit(store, now),
		app.NewHasPremium(store, now),
		app.NewApplyStoreNotification(store, passthroughTx{}, notifyfake.New("draft-secret"), now),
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

type frozenClock struct{ now time.Time }

func (c frozenClock) Now() time.Time { return c.now }

type memStore struct {
	records  map[domain.UserID]domain.Record
	receipts map[string]domain.UserID
}

func newMemStore() *memStore {
	return &memStore{records: make(map[domain.UserID]domain.Record), receipts: make(map[string]domain.UserID)}
}

func (s *memStore) GetRecord(_ context.Context, userID domain.UserID) (domain.Record, error) {
	rec, ok := s.records[userID]
	if !ok {
		return domain.Record{}, app.ErrNotFound
	}
	return rec, nil
}

func (s *memStore) GrantPremium(_ context.Context, userID domain.UserID, store domain.Store, receipt string, expiresAt time.Time) error {
	key := string(store) + "\x00" + receipt
	if _, used := s.receipts[key]; used {
		return domain.ErrReceiptUsed
	}
	s.receipts[key] = userID
	s.records[userID] = domain.Record{Plan: domain.PlanPremium, ExpiresAt: expiresAt}
	return nil
}

func (s *memStore) SetPremiumUntil(_ context.Context, userID domain.UserID, expiresAt time.Time) error {
	s.records[userID] = domain.Record{Plan: domain.PlanPremium, ExpiresAt: expiresAt}
	return nil
}

func (s *memStore) RevokePremium(_ context.Context, userID domain.UserID) error {
	s.records[userID] = domain.Record{Plan: domain.PlanBase}
	return nil
}

func (s *memStore) UserByReceipt(_ context.Context, store domain.Store, receipt string) (domain.UserID, error) {
	userID, ok := s.receipts[string(store)+"\x00"+receipt]
	if !ok {
		return "", app.ErrNotFound
	}
	return userID, nil
}

func (s *memStore) RememberNotification(context.Context, domain.Store, string) error {
	return nil
}

func (s *memStore) ExpirePremium(_ context.Context, userID domain.UserID, expiresAt time.Time) error {
	rec, ok := s.records[userID]
	if !ok {
		return app.ErrNotFound
	}
	rec.ExpiresAt = expiresAt
	s.records[userID] = rec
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
