package app_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
)

const (
	userA = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	userB = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
	aptA  = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
)

var testNow = time.Date(2026, 3, 15, 12, 0, 0, 0, time.UTC)

func testClock() frozenClock { return frozenClock{now: testNow} }

func TestGetEntitlementDefaultsToBase(t *testing.T) {
	t.Parallel()
	uc := app.NewGetEntitlement(newMemStore(), testClock())

	got, err := uc.Handle(t.Context(), userA)
	require.NoError(t, err)
	assert.Equal(t, domain.Base(), got)

	limit, err := app.NewApartmentLimit(newMemStore(), testClock()).Handle(t.Context(), userA)
	require.NoError(t, err)
	assert.Equal(t, 1, limit)

	premium, err := app.NewHasPremium(newMemStore(), testClock()).Handle(t.Context(), userA)
	require.NoError(t, err)
	assert.False(t, premium)
}

func TestSubmitPurchaseGrantsPremiumOnAcceptedReceipt(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	verifier := &fakeVerifier{accept: true}
	uc := app.NewSubmitPurchase(store, immediateTx{}, verifier, fakeMembership{}, testClock())

	got, err := uc.Handle(t.Context(), userA, "google_play", "ok:one")
	require.NoError(t, err)
	assert.Equal(t, domain.PremiumUntil(domain.NextExpiry(testNow)), got)
	assert.Equal(t, 1, verifier.calls)

	ent, err := app.NewGetEntitlement(store, testClock()).Handle(t.Context(), userA)
	require.NoError(t, err)
	assert.Equal(t, domain.PremiumUntil(domain.NextExpiry(testNow)), ent)
}

func TestSubmitPurchaseLeavesBaseWhenStoreRefuses(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	verifier := &fakeVerifier{accept: false}
	uc := app.NewSubmitPurchase(store, immediateTx{}, verifier, fakeMembership{}, testClock())

	got, err := uc.Handle(t.Context(), userA, "app_store", "refuse:one")
	require.NoError(t, err)
	assert.Equal(t, domain.Base(), got)

	ent, err := app.NewGetEntitlement(store, testClock()).Handle(t.Context(), userA)
	require.NoError(t, err)
	assert.Equal(t, domain.Base(), ent)
}

func TestSubmitPurchaseRejectsReusedReceipt(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	uc := app.NewSubmitPurchase(store, immediateTx{}, &fakeVerifier{accept: true}, fakeMembership{}, testClock())

	_, err := uc.Handle(t.Context(), userA, "app_store", "ok:shared")
	require.NoError(t, err)

	_, err = uc.Handle(t.Context(), userB, "app_store", "ok:shared")
	require.ErrorIs(t, err, domain.ErrReceiptUsed)
}

func TestSubmitPurchaseRefusesTenantBeforeStore(t *testing.T) {
	t.Parallel()
	apartmentID, err := domain.ParseApartmentID(aptA)
	require.NoError(t, err)
	userID, err := domain.ParseUserID(userA)
	require.NoError(t, err)

	verifier := &fakeVerifier{accept: true}
	uc := app.NewSubmitPurchase(newMemStore(), immediateTx{}, verifier, fakeMembership{
		occupancy: map[domain.UserID][]domain.Occupancy{
			userID: {{ApartmentID: apartmentID, Role: domain.RoleTenant}},
		},
		members: map[domain.ApartmentID][]domain.Member{
			apartmentID: {{Role: domain.RoleLandlord}, {Role: domain.RoleTenant}},
		},
	}, testClock())

	_, err = uc.Handle(t.Context(), userA, "app_store", "ok:tenant")
	require.ErrorIs(t, err, domain.ErrTenantCannotPurchase)
	assert.Equal(t, 0, verifier.calls)
}

func TestSubmitPurchaseAllowsTenantWithoutLandlord(t *testing.T) {
	t.Parallel()
	apartmentID, err := domain.ParseApartmentID(aptA)
	require.NoError(t, err)
	userID, err := domain.ParseUserID(userA)
	require.NoError(t, err)

	uc := app.NewSubmitPurchase(newMemStore(), immediateTx{}, &fakeVerifier{accept: true}, fakeMembership{
		occupancy: map[domain.UserID][]domain.Occupancy{
			userID: {{ApartmentID: apartmentID, Role: domain.RoleTenant}},
		},
		members: map[domain.ApartmentID][]domain.Member{
			apartmentID: {{Role: domain.RoleTenant}},
		},
	}, testClock())

	got, err := uc.Handle(t.Context(), userA, "app_store", "ok:solo-tenant")
	require.NoError(t, err)
	assert.Equal(t, domain.PlanPremium, got.Plan)
}

func TestExpiredPremiumReadsAsBase(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	clock := testClock()
	uc := app.NewSubmitPurchase(store, immediateTx{}, &fakeVerifier{accept: true}, fakeMembership{}, clock)
	_, err := uc.Handle(t.Context(), userA, "app_store", "ok:expire")
	require.NoError(t, err)

	userID, err := domain.ParseUserID(userA)
	require.NoError(t, err)
	require.NoError(t, store.ExpirePremium(t.Context(), userID, testNow.Add(-time.Hour)))

	got, err := app.NewGetEntitlement(store, clock).Handle(t.Context(), userA)
	require.NoError(t, err)
	assert.Equal(t, domain.Base(), got)

	limit, err := app.NewApartmentLimit(store, clock).Handle(t.Context(), userA)
	require.NoError(t, err)
	assert.Equal(t, 1, limit)

	premium, err := app.NewHasPremium(store, clock).Handle(t.Context(), userA)
	require.NoError(t, err)
	assert.False(t, premium)
}

func TestStoreNotificationRenewsAndRevokes(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	clock := testClock()
	_, err := app.NewSubmitPurchase(store, immediateTx{}, &fakeVerifier{accept: true}, fakeMembership{}, clock).
		Handle(t.Context(), userA, "app_store", "ok:life")
	require.NoError(t, err)
	firstExpiry := domain.NextExpiry(testNow)

	renew := app.NewApplyStoreNotification(store, immediateTx{}, stubParser{note: domain.Notification{
		ID: "n-renew", Receipt: "ok:life", Action: domain.NotifyRenew,
	}}, clock)
	require.NoError(t, renew.Handle(t.Context(), "app_store", []byte(`{}`), app.NotifyAuth{}))

	got, err := app.NewGetEntitlement(store, clock).Handle(t.Context(), userA)
	require.NoError(t, err)
	assert.Equal(t, domain.RenewFrom(testNow, firstExpiry), got.ExpiresAt)

	require.NoError(t, renew.Handle(t.Context(), "app_store", []byte(`{}`), app.NotifyAuth{}))
	again, err := app.NewGetEntitlement(store, clock).Handle(t.Context(), userA)
	require.NoError(t, err)
	assert.Equal(t, got.ExpiresAt, again.ExpiresAt)

	revoke := app.NewApplyStoreNotification(store, immediateTx{}, stubParser{note: domain.Notification{
		ID: "n-revoke", Receipt: "ok:life", Action: domain.NotifyRevoke,
	}}, clock)
	require.NoError(t, revoke.Handle(t.Context(), "app_store", []byte(`{}`), app.NotifyAuth{}))

	base, err := app.NewGetEntitlement(store, clock).Handle(t.Context(), userA)
	require.NoError(t, err)
	assert.Equal(t, domain.Base(), base)
}

func TestStoreNotificationUnknownReceiptDoesNotGrant(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	uc := app.NewApplyStoreNotification(store, immediateTx{}, stubParser{note: domain.Notification{
		ID: "n-unknown", Receipt: "ok:missing", Action: domain.NotifyRenew,
	}}, testClock())
	require.NoError(t, uc.Handle(t.Context(), "google_play", []byte(`{}`), app.NotifyAuth{}))

	got, err := app.NewGetEntitlement(store, testClock()).Handle(t.Context(), userA)
	require.NoError(t, err)
	assert.Equal(t, domain.Base(), got)
}
