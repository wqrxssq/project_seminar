package app_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

const (
	apartmentA = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	apartmentB = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	userA      = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	userB      = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
)

func TestClaimOwnerMakesCreatorTheOnlyOwner(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	claim := app.NewClaimOwner(store, immediateTx{})

	require.NoError(t, claim.Handle(t.Context(), apartmentA, userA, "landlord", 5))
	got, err := app.NewAuthorize(store).Handle(t.Context(), apartmentA, userA)
	require.NoError(t, err)
	assert.Equal(t, domain.RoleLandlord, got.Role)
	assert.True(t, got.Owner)

	members, err := app.NewListMembers(store).Handle(t.Context(), apartmentA)
	require.NoError(t, err)
	require.Len(t, members, 1)
	assert.Equal(t, domain.RoleLandlord, members[0].Role)
}

func TestClaimOwnerResidentHasNoTenantSide(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	require.NoError(t, app.NewClaimOwner(store, immediateTx{}).Handle(t.Context(), apartmentA, userA, "resident", 5))

	members, err := app.NewListMembers(store).Handle(t.Context(), apartmentA)
	require.NoError(t, err)
	require.Len(t, members, 1)
	assert.Equal(t, domain.RoleResident, members[0].Role)
	assert.Equal(t, domain.SideLandlord, members[0].Side)
}

func TestClaimOwnerIsIdempotent(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	claim := app.NewClaimOwner(store, immediateTx{})
	require.NoError(t, claim.Handle(t.Context(), apartmentA, userA, "tenant", 1))
	require.NoError(t, claim.Handle(t.Context(), apartmentA, userA, "tenant", 1))

	listed, err := app.NewListUserApartments(store).Handle(t.Context(), userA)
	require.NoError(t, err)
	assert.Len(t, listed, 1)
}

func TestClaimOwnerHonoursLimit(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	claim := app.NewClaimOwner(store, immediateTx{})
	require.NoError(t, claim.Handle(t.Context(), apartmentA, userA, "landlord", 1))
	err := claim.Handle(t.Context(), apartmentB, userA, "tenant", 1)
	require.ErrorIs(t, err, domain.ErrApartmentLimit)
}

func TestClaimOwnerRejectsSecondOwnerOnSide(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	claim := app.NewClaimOwner(store, immediateTx{})
	require.NoError(t, claim.Handle(t.Context(), apartmentA, userA, "landlord", 5))
	err := claim.Handle(t.Context(), apartmentA, userB, "landlord", 5)
	require.ErrorIs(t, err, domain.ErrSideHasOwner)
}

func TestAuthorizeRejectsStranger(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	require.NoError(t, app.NewClaimOwner(store, immediateTx{}).Handle(t.Context(), apartmentA, userA, "tenant", 5))

	_, err := app.NewAuthorize(store).Handle(t.Context(), apartmentA, userB)
	require.ErrorIs(t, err, domain.ErrNotMember)
}

func TestClaimOwnerRejectsBadInput(t *testing.T) {
	t.Parallel()
	claim := app.NewClaimOwner(newFakeStore(), immediateTx{})
	require.ErrorIs(t, claim.Handle(t.Context(), "nope", userA, "landlord", 1), domain.ErrInvalidApartmentID)
	require.ErrorIs(t, claim.Handle(t.Context(), apartmentA, "nope", "landlord", 1), domain.ErrInvalidUserID)
	require.ErrorIs(t, claim.Handle(t.Context(), apartmentA, userA, "owner", 1), domain.ErrInvalidRole)
	require.ErrorIs(t, claim.Handle(t.Context(), apartmentA, userA, "landlord", 0), domain.ErrInvalidLimit)
}
