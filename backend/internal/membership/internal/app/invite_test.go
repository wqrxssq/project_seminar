package app_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

func TestAcceptCounterpartyMakesEmptySideOwner(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	clock := fakeClock{now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}
	require.NoError(t, app.NewClaimOwner(store, immediateTx{}).Handle(t.Context(), apartmentA, userA, "landlord", 5))

	invite, err := app.NewCreateInvite(store, immediateTx{}, fakePremium{}, clock, &seqCodes{}).
		Handle(t.Context(), apartmentA, userA, "counterparty")
	require.NoError(t, err)
	assert.Equal(t, domain.InviteCounterparty, invite.Kind)
	assert.Equal(t, clock.now.Add(domain.InviteTTL), invite.ExpiresAt)

	got, err := app.NewAcceptInvite(store, immediateTx{}, fakePremium{}, clock).Handle(t.Context(), invite.Code, userB)
	require.NoError(t, err)
	assert.Equal(t, domain.RoleTenant, got.Role)
	assert.True(t, got.Owner)

	opened, err := app.NewAuthorize(store).Handle(t.Context(), apartmentA, userB)
	require.NoError(t, err)
	assert.Equal(t, domain.RoleTenant, opened.Role)
}

func TestAcceptInviteReplayDoesNotDuplicate(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	clock := fakeClock{now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}
	require.NoError(t, app.NewClaimOwner(store, immediateTx{}).Handle(t.Context(), apartmentA, userA, "tenant", 5))
	invite, err := app.NewCreateInvite(store, immediateTx{}, fakePremium{}, clock, &seqCodes{}).
		Handle(t.Context(), apartmentA, userA, "counterparty")
	require.NoError(t, err)

	accept := app.NewAcceptInvite(store, immediateTx{}, fakePremium{}, clock)
	first, err := accept.Handle(t.Context(), invite.Code, userB)
	require.NoError(t, err)
	second, err := accept.Handle(t.Context(), invite.Code, userB)
	require.NoError(t, err)
	assert.Equal(t, first, second)

	members, err := app.NewListMembers(store).Handle(t.Context(), apartmentA)
	require.NoError(t, err)
	assert.Len(t, members, 2)
}

func TestAcceptInviteRejectsOtherSide(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	clock := fakeClock{now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}
	claim := app.NewClaimOwner(store, immediateTx{})
	require.NoError(t, claim.Handle(t.Context(), apartmentA, userA, "landlord", 5))
	require.NoError(t, claim.Handle(t.Context(), apartmentA, userB, "tenant", 5))

	invite, err := app.NewCreateInvite(store, immediateTx{}, fakePremium{}, clock, &seqCodes{}).
		Handle(t.Context(), apartmentA, userB, "counterparty")
	require.NoError(t, err)
	_, err = app.NewAcceptInvite(store, immediateTx{}, fakePremium{}, clock).Handle(t.Context(), invite.Code, userB)
	require.ErrorIs(t, err, domain.ErrAlreadyMember)

	got, err := app.NewAuthorize(store).Handle(t.Context(), apartmentA, userB)
	require.NoError(t, err)
	assert.Equal(t, domain.RoleTenant, got.Role)
}

func TestExpiredInviteDoesNotChangeMembership(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	created := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	require.NoError(t, app.NewClaimOwner(store, immediateTx{}).Handle(t.Context(), apartmentA, userA, "landlord", 5))
	invite, err := app.NewCreateInvite(store, immediateTx{}, fakePremium{}, fakeClock{now: created}, &seqCodes{}).
		Handle(t.Context(), apartmentA, userA, "counterparty")
	require.NoError(t, err)

	late := fakeClock{now: created.Add(domain.InviteTTL + time.Hour)}
	_, err = app.NewAcceptInvite(store, immediateTx{}, fakePremium{}, late).Handle(t.Context(), invite.Code, userB)
	require.ErrorIs(t, err, domain.ErrInviteExpired)

	_, err = app.NewAuthorize(store).Handle(t.Context(), apartmentA, userB)
	require.ErrorIs(t, err, domain.ErrNotMember)
}

func TestLiveInTenantInviteConvertsInviter(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	clock := fakeClock{now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}
	require.NoError(t, app.NewClaimOwner(store, immediateTx{}).Handle(t.Context(), apartmentA, userA, "resident", 5))
	invite, err := app.NewCreateInvite(store, immediateTx{}, fakePremium{}, clock, &seqCodes{}).
		Handle(t.Context(), apartmentA, userA, "counterparty")
	require.NoError(t, err)

	got, err := app.NewAcceptInvite(store, immediateTx{}, fakePremium{}, clock).Handle(t.Context(), invite.Code, userB)
	require.NoError(t, err)
	assert.Equal(t, domain.RoleTenant, got.Role)
	assert.True(t, got.Owner)

	inviter, err := app.NewAuthorize(store).Handle(t.Context(), apartmentA, userA)
	require.NoError(t, err)
	assert.Equal(t, domain.RoleLandlord, inviter.Role)
	assert.True(t, inviter.Owner)
}

func TestSameSideInviteRequiresPremium(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	clock := fakeClock{now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}
	require.NoError(t, app.NewClaimOwner(store, immediateTx{}).Handle(t.Context(), apartmentA, userA, "landlord", 5))

	_, err := app.NewCreateInvite(store, immediateTx{}, fakePremium{}, clock, &seqCodes{}).
		Handle(t.Context(), apartmentA, userA, "same_side")
	require.ErrorIs(t, err, domain.ErrPremiumRequired)
}

func TestTenantSameSideUsesLandlordPremium(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	clock := fakeClock{now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}
	landlordID, err := domain.ParseUserID(userA)
	require.NoError(t, err)
	premium := fakePremium{allow: map[domain.UserID]bool{landlordID: true}}
	require.NoError(t, app.NewClaimOwner(store, immediateTx{}).Handle(t.Context(), apartmentA, userA, "landlord", 5))

	counterparty, err := app.NewCreateInvite(store, immediateTx{}, premium, clock, &seqCodes{}).
		Handle(t.Context(), apartmentA, userA, "counterparty")
	require.NoError(t, err)
	_, err = app.NewAcceptInvite(store, immediateTx{}, premium, clock).Handle(t.Context(), counterparty.Code, userB)
	require.NoError(t, err)

	_, err = app.NewCreateInvite(store, immediateTx{}, fakePremium{}, clock, &seqCodes{}).
		Handle(t.Context(), apartmentA, userB, "same_side")
	require.ErrorIs(t, err, domain.ErrPremiumRequired)

	invite, err := app.NewCreateInvite(store, immediateTx{}, premium, clock, &seqCodes{}).
		Handle(t.Context(), apartmentA, userB, "same_side")
	require.NoError(t, err)

	got, err := app.NewAcceptInvite(store, immediateTx{}, premium, clock).Handle(t.Context(), invite.Code, userC)
	require.NoError(t, err)
	assert.Equal(t, domain.RoleTenant, got.Role)
	assert.False(t, got.Owner)
}

func TestSameSideInviteJoinsWithoutOwnerOnPremium(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	clock := fakeClock{now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}
	premium := fakePremium{all: true}
	require.NoError(t, app.NewClaimOwner(store, immediateTx{}).Handle(t.Context(), apartmentA, userA, "landlord", 5))
	invite, err := app.NewCreateInvite(store, immediateTx{}, premium, clock, &seqCodes{}).
		Handle(t.Context(), apartmentA, userA, "same_side")
	require.NoError(t, err)

	got, err := app.NewAcceptInvite(store, immediateTx{}, premium, clock).Handle(t.Context(), invite.Code, userB)
	require.NoError(t, err)
	assert.Equal(t, domain.RoleLandlord, got.Role)
	assert.False(t, got.Owner)

	err = app.NewTransferOwnership(store, immediateTx{}).Handle(t.Context(), apartmentA, userB, userA)
	require.ErrorIs(t, err, domain.ErrNotOwner)
	err = app.NewRemoveMember(store, immediateTx{}).Handle(t.Context(), apartmentA, userB, userA)
	require.ErrorIs(t, err, domain.ErrNotOwner)
}

func TestTransferOwnershipMovesOwnerFlag(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	clock := fakeClock{now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}
	premium := fakePremium{all: true}
	require.NoError(t, app.NewClaimOwner(store, immediateTx{}).Handle(t.Context(), apartmentA, userA, "landlord", 5))
	invite, err := app.NewCreateInvite(store, immediateTx{}, premium, clock, &seqCodes{}).
		Handle(t.Context(), apartmentA, userA, "same_side")
	require.NoError(t, err)
	_, err = app.NewAcceptInvite(store, immediateTx{}, premium, clock).Handle(t.Context(), invite.Code, userB)
	require.NoError(t, err)

	require.NoError(t, app.NewTransferOwnership(store, immediateTx{}).Handle(t.Context(), apartmentA, userA, userB))

	prev, err := app.NewAuthorize(store).Handle(t.Context(), apartmentA, userA)
	require.NoError(t, err)
	assert.False(t, prev.Owner)
	next, err := app.NewAuthorize(store).Handle(t.Context(), apartmentA, userB)
	require.NoError(t, err)
	assert.True(t, next.Owner)

	err = app.NewTransferOwnership(store, immediateTx{}).Handle(t.Context(), apartmentA, userA, userB)
	require.ErrorIs(t, err, domain.ErrNotOwner)
}

func TestRemoveMemberClosesCoMember(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	clock := fakeClock{now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}
	premium := fakePremium{all: true}
	require.NoError(t, app.NewClaimOwner(store, immediateTx{}).Handle(t.Context(), apartmentA, userA, "landlord", 5))
	invite, err := app.NewCreateInvite(store, immediateTx{}, premium, clock, &seqCodes{}).
		Handle(t.Context(), apartmentA, userA, "same_side")
	require.NoError(t, err)
	_, err = app.NewAcceptInvite(store, immediateTx{}, premium, clock).Handle(t.Context(), invite.Code, userB)
	require.NoError(t, err)

	require.NoError(t, app.NewRemoveMember(store, immediateTx{}).Handle(t.Context(), apartmentA, userA, userB))
	_, err = app.NewAuthorize(store).Handle(t.Context(), apartmentA, userB)
	require.ErrorIs(t, err, domain.ErrNotMember)
	owner, err := app.NewAuthorize(store).Handle(t.Context(), apartmentA, userA)
	require.NoError(t, err)
	assert.True(t, owner.Owner)
}

func TestPreviewInviteShowsApartmentWithoutJoining(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	clock := fakeClock{now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}
	require.NoError(t, app.NewClaimOwner(store, immediateTx{}).Handle(t.Context(), apartmentA, userA, "landlord", 5))
	invite, err := app.NewCreateInvite(store, immediateTx{}, fakePremium{}, clock, &seqCodes{}).
		Handle(t.Context(), apartmentA, userA, "counterparty")
	require.NoError(t, err)

	got, err := app.NewPreviewInvite(store, clock).Handle(t.Context(), invite.Code, userB)
	require.NoError(t, err)
	assert.Equal(t, invite.ApartmentID, got.ApartmentID)
	assert.Equal(t, domain.RoleTenant, got.InvitedRole)
	assert.Equal(t, domain.InviteCounterparty, got.Kind)
	assert.Equal(t, invite.ExpiresAt, got.ExpiresAt)

	_, err = app.NewAuthorize(store).Handle(t.Context(), apartmentA, userB)
	require.ErrorIs(t, err, domain.ErrNotMember)
}

func TestPreviewInviteRejectsExpiredAndMissing(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	created := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	require.NoError(t, app.NewClaimOwner(store, immediateTx{}).Handle(t.Context(), apartmentA, userA, "landlord", 5))
	invite, err := app.NewCreateInvite(store, immediateTx{}, fakePremium{}, fakeClock{now: created}, &seqCodes{}).
		Handle(t.Context(), apartmentA, userA, "counterparty")
	require.NoError(t, err)

	late := fakeClock{now: created.Add(domain.InviteTTL + time.Hour)}
	_, err = app.NewPreviewInvite(store, late).Handle(t.Context(), invite.Code, userB)
	require.ErrorIs(t, err, domain.ErrInviteExpired)

	_, err = app.NewPreviewInvite(store, fakeClock{now: created}).Handle(t.Context(), "missing-code", userB)
	require.ErrorIs(t, err, domain.ErrInviteNotFound)

	_, err = app.NewAuthorize(store).Handle(t.Context(), apartmentA, userB)
	require.ErrorIs(t, err, domain.ErrNotMember)
}

func TestCreateInviteRejectsStranger(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	clock := fakeClock{now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}
	require.NoError(t, app.NewClaimOwner(store, immediateTx{}).Handle(t.Context(), apartmentA, userA, "landlord", 5))
	_, err := app.NewCreateInvite(store, immediateTx{}, fakePremium{}, clock, &seqCodes{}).
		Handle(t.Context(), apartmentA, userB, "counterparty")
	require.ErrorIs(t, err, domain.ErrNotMember)
}
