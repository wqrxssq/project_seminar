package app_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

const (
	apartmentID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	userA       = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	userB       = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
)

func TestCreateApartmentActivatesEmptyPassport(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	members := newFakeMembership()
	uc := app.NewCreateApartment(store, members, allowAll{limit: 1000}, fixedIDs{id: apartmentID}, immediateTx{})

	got, err := uc.Handle(t.Context(), userA, "resident")
	require.NoError(t, err)
	assert.Equal(t, domain.ApartmentID(apartmentID), got.Apartment.ID)
	assert.Equal(t, domain.StatusActive, got.Apartment.Status)
	assert.Equal(t, domain.RoleResident, got.Role)
	require.Len(t, got.Members, 1)
	assert.True(t, got.Members[0].Owner)
	assert.Equal(t, domain.RoleResident, got.Members[0].Role)
}

func TestCreateApartmentDropsProvisioningWhenClaimFails(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	members := newFakeMembership()
	members.claim = domain.ErrApartmentLimit
	uc := app.NewCreateApartment(store, members, allowAll{limit: 1}, fixedIDs{id: apartmentID}, immediateTx{})

	_, err := uc.Handle(t.Context(), userA, "landlord")
	require.ErrorIs(t, err, domain.ErrApartmentLimit)
	_, err = store.Get(t.Context(), apartmentID)
	require.ErrorIs(t, err, app.ErrNotFound)
}

func TestCreateApartmentDropsProvisioningWhenClaimFailsOnCancelledContext(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	members := newFakeMembership()
	ctx, cancel := context.WithCancel(t.Context())
	members.claimHook = cancel
	members.claim = errors.New("membership down")
	uc := app.NewCreateApartment(store, members, allowAll{limit: 1}, fixedIDs{id: apartmentID}, immediateTx{})

	_, err := uc.Handle(ctx, userA, "landlord")
	require.Error(t, err)
	_, err = store.Get(t.Context(), apartmentID)
	require.ErrorIs(t, err, app.ErrNotFound)
}

func TestCreateApartmentFinishesActivateAfterClaimTimeout(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	members := newFakeMembership()
	members.claimAfterWrite = context.DeadlineExceeded
	uc := app.NewCreateApartment(store, members, allowAll{limit: 1000}, fixedIDs{id: apartmentID}, immediateTx{})

	got, err := uc.Handle(t.Context(), userA, "landlord")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusActive, got.Apartment.Status)
	assert.True(t, got.Members[0].Owner)
}

func TestGetApartmentActivatesLeftoverProvisioning(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	members := newFakeMembership()
	uc := app.NewCreateApartment(store, members, allowAll{limit: 1000}, fixedIDs{id: apartmentID}, immediateTx{})

	store.activateErr = errors.New("activate failed")
	_, err := uc.Handle(t.Context(), userA, "tenant")
	require.Error(t, err)
	pending, err := store.Get(t.Context(), apartmentID)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusProvisioning, pending.Status)

	store.activateErr = nil
	got, err := app.NewGetApartment(store, members).Handle(t.Context(), userA, apartmentID)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusActive, got.Apartment.Status)
}

func TestCreateApartmentRetryFinishesLeftoverInsteadOfDuplicating(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	members := newFakeMembership()
	ids := &seqIDs{ids: []domain.ApartmentID{apartmentID, "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"}}
	uc := app.NewCreateApartment(store, members, allowAll{limit: 1000}, ids, immediateTx{})

	store.activateErr = errors.New("activate failed")
	_, err := uc.Handle(t.Context(), userA, "tenant")
	require.Error(t, err)

	store.activateErr = nil
	retried, err := uc.Handle(t.Context(), userA, "tenant")
	require.NoError(t, err)
	assert.Equal(t, domain.ApartmentID(apartmentID), retried.Apartment.ID)
	listed, err := app.NewListApartments(store, members).Handle(t.Context(), userA)
	require.NoError(t, err)
	require.Len(t, listed, 1)
}

func TestGetApartmentHidesDataWithoutMembership(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	members := newFakeMembership()
	create := app.NewCreateApartment(store, members, allowAll{limit: 1000}, fixedIDs{id: apartmentID}, immediateTx{})
	_, err := create.Handle(t.Context(), userA, "tenant")
	require.NoError(t, err)

	got, err := app.NewGetApartment(store, members).Handle(t.Context(), userA, apartmentID)
	require.NoError(t, err)
	assert.Equal(t, domain.RoleTenant, got.Role)

	_, err = app.NewGetApartment(store, members).Handle(t.Context(), userB, apartmentID)
	require.ErrorIs(t, err, domain.ErrNotMember)
}

func TestGetApartmentDoesNotReturnDataWhenAuthorizeFails(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	members := newFakeMembership()
	create := app.NewCreateApartment(store, members, allowAll{limit: 1000}, fixedIDs{id: apartmentID}, immediateTx{})
	_, err := create.Handle(t.Context(), userA, "landlord")
	require.NoError(t, err)

	members.authErr = errors.New("membership down")
	_, err = app.NewGetApartment(store, members).Handle(t.Context(), userA, apartmentID)
	require.Error(t, err)
	assert.NotErrorIs(t, err, domain.ErrNotMember)
}

func TestListActiveApartmentIDsReturnsCreatedPassport(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	members := newFakeMembership()
	_, err := app.NewCreateApartment(store, members, allowAll{limit: 1000}, fixedIDs{id: apartmentID}, immediateTx{}).
		Handle(t.Context(), userA, "resident")
	require.NoError(t, err)

	ids, err := app.NewListActiveApartmentIDs(store).Handle(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []domain.ApartmentID{apartmentID}, ids)
}

func TestListApartmentsReturnsCreatedPassport(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	members := newFakeMembership()
	create := app.NewCreateApartment(store, members, allowAll{limit: 1000}, fixedIDs{id: apartmentID}, immediateTx{})
	_, err := create.Handle(t.Context(), userA, "landlord")
	require.NoError(t, err)

	listed, err := app.NewListApartments(store, members).Handle(t.Context(), userA)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Equal(t, domain.RoleLandlord, listed[0].Role)

	empty, err := app.NewListApartments(store, members).Handle(t.Context(), userB)
	require.NoError(t, err)
	assert.Empty(t, empty)
}

func TestGetUnknownApartmentIsNotFound(t *testing.T) {
	t.Parallel()
	_, err := app.NewGetApartment(newMemStore(), newFakeMembership()).Handle(t.Context(), userA, apartmentID)
	require.ErrorIs(t, err, domain.ErrApartmentNotFound)
}
