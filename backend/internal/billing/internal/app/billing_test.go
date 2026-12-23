package app_test

import (
	"testing"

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

func TestGetEntitlementDefaultsToBase(t *testing.T) {
	t.Parallel()
	uc := app.NewGetEntitlement(newMemStore())

	got, err := uc.Handle(t.Context(), userA)
	require.NoError(t, err)
	assert.Equal(t, domain.Base(), got)

	limit, err := app.NewApartmentLimit(newMemStore()).Handle(t.Context(), userA)
	require.NoError(t, err)
	assert.Equal(t, 1, limit)

	premium, err := app.NewHasPremium(newMemStore()).Handle(t.Context(), userA)
	require.NoError(t, err)
	assert.False(t, premium)
}

func TestSubmitPurchaseGrantsPremiumOnAcceptedReceipt(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	verifier := &fakeVerifier{accept: true}
	uc := app.NewSubmitPurchase(store, immediateTx{}, verifier, fakeMembership{})

	got, err := uc.Handle(t.Context(), userA, "google_play", "ok:one")
	require.NoError(t, err)
	assert.Equal(t, domain.Premium(), got)
	assert.Equal(t, 1, verifier.calls)

	ent, err := app.NewGetEntitlement(store).Handle(t.Context(), userA)
	require.NoError(t, err)
	assert.Equal(t, domain.Premium(), ent)
}

func TestSubmitPurchaseLeavesBaseWhenStoreRefuses(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	verifier := &fakeVerifier{accept: false}
	uc := app.NewSubmitPurchase(store, immediateTx{}, verifier, fakeMembership{})

	got, err := uc.Handle(t.Context(), userA, "app_store", "refuse:one")
	require.NoError(t, err)
	assert.Equal(t, domain.Base(), got)

	ent, err := app.NewGetEntitlement(store).Handle(t.Context(), userA)
	require.NoError(t, err)
	assert.Equal(t, domain.Base(), ent)
}

func TestSubmitPurchaseRejectsReusedReceipt(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	uc := app.NewSubmitPurchase(store, immediateTx{}, &fakeVerifier{accept: true}, fakeMembership{})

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
	})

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
	})

	got, err := uc.Handle(t.Context(), userA, "app_store", "ok:solo-tenant")
	require.NoError(t, err)
	assert.Equal(t, domain.Premium(), got)
}
