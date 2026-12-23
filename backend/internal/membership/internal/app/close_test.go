package app_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

const userC = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"

func TestCloseTenantSideRevokesTenantsAndBumpsGeneration(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	clock := fakeClock{now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}
	premium := fakePremium{all: true}
	require.NoError(t, app.NewClaimOwner(store, immediateTx{}).Handle(t.Context(), apartmentA, userA, "landlord", 5))

	invite, err := app.NewCreateInvite(store, immediateTx{}, fakePremium{}, clock, &seqCodes{}).
		Handle(t.Context(), apartmentA, userA, "counterparty")
	require.NoError(t, err)
	_, err = app.NewAcceptInvite(store, immediateTx{}, fakePremium{}, clock).Handle(t.Context(), invite.Code, userB)
	require.NoError(t, err)

	same, err := app.NewCreateInvite(store, immediateTx{}, premium, clock, &seqCodes{}).
		Handle(t.Context(), apartmentA, userB, "same_side")
	require.NoError(t, err)
	_, err = app.NewAcceptInvite(store, immediateTx{}, premium, clock).Handle(t.Context(), same.Code, userC)
	require.NoError(t, err)

	before, err := app.NewAuthorize(store).Handle(t.Context(), apartmentA, userA)
	require.NoError(t, err)
	assert.Equal(t, domain.DefaultTenantGeneration, before.TenantGeneration)

	require.NoError(t, app.NewCloseTenantSide(store, immediateTx{}).Handle(t.Context(), apartmentA, userA))

	_, err = app.NewAuthorize(store).Handle(t.Context(), apartmentA, userB)
	require.ErrorIs(t, err, domain.ErrNotMember)
	_, err = app.NewAuthorize(store).Handle(t.Context(), apartmentA, userC)
	require.ErrorIs(t, err, domain.ErrNotMember)

	landlord, err := app.NewAuthorize(store).Handle(t.Context(), apartmentA, userA)
	require.NoError(t, err)
	assert.Equal(t, domain.RoleLandlord, landlord.Role)
	assert.True(t, landlord.Owner)
	assert.Equal(t, domain.DefaultTenantGeneration+1, landlord.TenantGeneration)

	members, err := app.NewListMembers(store).Handle(t.Context(), apartmentA)
	require.NoError(t, err)
	require.Len(t, members, 1)
	assert.Equal(t, domain.UserID(userA), members[0].UserID)
}

func TestCloseTenantSideRejectsNonOwnerAndTenant(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	clock := fakeClock{now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}
	premium := fakePremium{all: true}
	require.NoError(t, app.NewClaimOwner(store, immediateTx{}).Handle(t.Context(), apartmentA, userA, "landlord", 5))

	coOwner, err := app.NewCreateInvite(store, immediateTx{}, premium, clock, &seqCodes{}).
		Handle(t.Context(), apartmentA, userA, "same_side")
	require.NoError(t, err)
	_, err = app.NewAcceptInvite(store, immediateTx{}, premium, clock).Handle(t.Context(), coOwner.Code, userC)
	require.NoError(t, err)

	tenantInvite, err := app.NewCreateInvite(store, immediateTx{}, fakePremium{}, clock, &seqCodes{}).
		Handle(t.Context(), apartmentA, userA, "counterparty")
	require.NoError(t, err)
	_, err = app.NewAcceptInvite(store, immediateTx{}, fakePremium{}, clock).Handle(t.Context(), tenantInvite.Code, userB)
	require.NoError(t, err)

	err = app.NewCloseTenantSide(store, immediateTx{}).Handle(t.Context(), apartmentA, userC)
	require.ErrorIs(t, err, domain.ErrNotOwner)
	err = app.NewCloseTenantSide(store, immediateTx{}).Handle(t.Context(), apartmentA, userB)
	require.ErrorIs(t, err, domain.ErrWrongSide)

	still, err := app.NewAuthorize(store).Handle(t.Context(), apartmentA, userB)
	require.NoError(t, err)
	assert.Equal(t, domain.RoleTenant, still.Role)
	assert.Equal(t, domain.DefaultTenantGeneration, still.TenantGeneration)
}

func TestCloseEmptyTenantSideIsNoOp(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	require.NoError(t, app.NewClaimOwner(store, immediateTx{}).Handle(t.Context(), apartmentA, userA, "landlord", 5))

	require.NoError(t, app.NewCloseTenantSide(store, immediateTx{}).Handle(t.Context(), apartmentA, userA))
	got, err := app.NewAuthorize(store).Handle(t.Context(), apartmentA, userA)
	require.NoError(t, err)
	assert.Equal(t, domain.DefaultTenantGeneration, got.TenantGeneration)

	require.NoError(t, app.NewCloseTenantSide(store, immediateTx{}).Handle(t.Context(), apartmentA, userA))
	again, err := app.NewAuthorize(store).Handle(t.Context(), apartmentA, userA)
	require.NoError(t, err)
	assert.Equal(t, domain.DefaultTenantGeneration, again.TenantGeneration)
}

func TestCloseTenantSideReplayDoesNotBumpAgain(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	clock := fakeClock{now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}
	require.NoError(t, app.NewClaimOwner(store, immediateTx{}).Handle(t.Context(), apartmentA, userA, "landlord", 5))
	invite, err := app.NewCreateInvite(store, immediateTx{}, fakePremium{}, clock, &seqCodes{}).
		Handle(t.Context(), apartmentA, userA, "counterparty")
	require.NoError(t, err)
	_, err = app.NewAcceptInvite(store, immediateTx{}, fakePremium{}, clock).Handle(t.Context(), invite.Code, userB)
	require.NoError(t, err)

	closeSide := app.NewCloseTenantSide(store, immediateTx{})
	require.NoError(t, closeSide.Handle(t.Context(), apartmentA, userA))
	require.NoError(t, closeSide.Handle(t.Context(), apartmentA, userA))

	got, err := app.NewAuthorize(store).Handle(t.Context(), apartmentA, userA)
	require.NoError(t, err)
	assert.Equal(t, domain.DefaultTenantGeneration+1, got.TenantGeneration)
}

func TestNewTenantInviteAfterCloseUsesNextGeneration(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	clock := fakeClock{now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}
	codes := &seqCodes{}
	require.NoError(t, app.NewClaimOwner(store, immediateTx{}).Handle(t.Context(), apartmentA, userA, "landlord", 5))
	first, err := app.NewCreateInvite(store, immediateTx{}, fakePremium{}, clock, codes).
		Handle(t.Context(), apartmentA, userA, "counterparty")
	require.NoError(t, err)
	_, err = app.NewAcceptInvite(store, immediateTx{}, fakePremium{}, clock).Handle(t.Context(), first.Code, userB)
	require.NoError(t, err)

	require.NoError(t, app.NewCloseTenantSide(store, immediateTx{}).Handle(t.Context(), apartmentA, userA))

	_, err = app.NewAcceptInvite(store, immediateTx{}, fakePremium{}, clock).Handle(t.Context(), first.Code, userB)
	require.ErrorIs(t, err, domain.ErrInviteNotFound)

	next, err := app.NewCreateInvite(store, immediateTx{}, fakePremium{}, clock, codes).
		Handle(t.Context(), apartmentA, userA, "counterparty")
	require.NoError(t, err)
	joined, err := app.NewAcceptInvite(store, immediateTx{}, fakePremium{}, clock).Handle(t.Context(), next.Code, userC)
	require.NoError(t, err)
	assert.Equal(t, domain.RoleTenant, joined.Role)
	assert.True(t, joined.Owner)

	opened, err := app.NewAuthorize(store).Handle(t.Context(), apartmentA, userC)
	require.NoError(t, err)
	assert.Equal(t, domain.DefaultTenantGeneration+1, opened.TenantGeneration)
}

func TestCloseTenantSideRejectsStranger(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	require.NoError(t, app.NewClaimOwner(store, immediateTx{}).Handle(t.Context(), apartmentA, userA, "landlord", 5))
	err := app.NewCloseTenantSide(store, immediateTx{}).Handle(t.Context(), apartmentA, userB)
	require.ErrorIs(t, err, domain.ErrNotMember)
}
