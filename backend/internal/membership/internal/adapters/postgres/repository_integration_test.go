//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
	platformpg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/pgtest"
)

const (
	apartmentA = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	apartmentB = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	userA      = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	userB      = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
	userC      = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"
)

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

type fixedCode struct{ code string }

func (c fixedCode) NewCode() (string, error) { return c.code, nil }

type premiumAll struct{}

func (premiumAll) HasPremium(context.Context, domain.UserID) (bool, error) { return true, nil }

type premiumNone struct{}

func (premiumNone) HasPremium(context.Context, domain.UserID) (bool, error) { return false, nil }

func TestClaimOwnerAgainstPostgres(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "membership")
	store := postgres.NewRepository(pool)
	tx := platformpg.NewTxManager(pool)
	claim := app.NewClaimOwner(store, tx)

	require.NoError(t, claim.Handle(t.Context(), apartmentA, userA, "resident", 1))
	got, err := app.NewAuthorize(store).Handle(t.Context(), apartmentA, userA)
	require.NoError(t, err)
	assert.Equal(t, domain.RoleResident, got.Role)
	assert.True(t, got.Owner)
	assert.Equal(t, domain.SideLandlord, got.Side)

	members, err := app.NewListMembers(store).Handle(t.Context(), apartmentA)
	require.NoError(t, err)
	require.Len(t, members, 1)

	require.NoError(t, claim.Handle(t.Context(), apartmentA, userA, "resident", 1))
	err = claim.Handle(t.Context(), apartmentB, userA, "tenant", 1)
	require.ErrorIs(t, err, domain.ErrApartmentLimit)

	_, err = app.NewAuthorize(store).Handle(t.Context(), apartmentA, userB)
	require.ErrorIs(t, err, domain.ErrNotMember)
}

func TestSecondOwnerOnSideIsRejected(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "membership")
	store := postgres.NewRepository(pool)
	claim := app.NewClaimOwner(store, platformpg.NewTxManager(pool))

	require.NoError(t, claim.Handle(t.Context(), apartmentA, userA, "landlord", 5))
	err := claim.Handle(t.Context(), apartmentA, userB, "landlord", 5)
	require.ErrorIs(t, err, domain.ErrSideHasOwner)
}

func TestSchemaRejectsPersonOnBothSides(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "membership")
	ctx := t.Context()

	_, err := pool.Exec(ctx, `INSERT INTO sides (apartment_id, side) VALUES ($1, 'landlord'), ($1, 'tenant')`, apartmentA)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `
		INSERT INTO memberships (apartment_id, user_id, side, role, is_owner)
		VALUES ($1, $2, 'landlord', 'landlord', true)`, apartmentA, userA)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `
		INSERT INTO memberships (apartment_id, user_id, side, role, is_owner)
		VALUES ($1, $2, 'tenant', 'tenant', true)`, apartmentA, userA)
	require.Error(t, err)
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	assert.Equal(t, "23505", pgErr.Code)
}

func TestSchemaRejectsResidentOnTenantSide(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "membership")
	ctx := t.Context()

	_, err := pool.Exec(ctx, `INSERT INTO sides (apartment_id, side) VALUES ($1, 'tenant')`, apartmentA)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `
		INSERT INTO memberships (apartment_id, user_id, side, role, is_owner)
		VALUES ($1, $2, 'tenant', 'resident', true)`, apartmentA, userA)
	require.Error(t, err)
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	assert.Equal(t, "23514", pgErr.Code)
}

func TestClaimOwnerSerializesUserSlots(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "membership")
	store := postgres.NewRepository(pool)
	claim := app.NewClaimOwner(store, platformpg.NewTxManager(pool))

	errCh := make(chan error, 2)
	go func() { errCh <- claim.Handle(t.Context(), apartmentA, userA, "landlord", 1) }()
	go func() { errCh <- claim.Handle(t.Context(), apartmentB, userA, "tenant", 1) }()

	var wins, limits int
	for range 2 {
		err := <-errCh
		if err == nil {
			wins++
			continue
		}
		if errors.Is(err, domain.ErrApartmentLimit) {
			limits++
			continue
		}
		require.NoError(t, err)
	}
	assert.Equal(t, 1, wins)
	assert.Equal(t, 1, limits)

	listed, err := app.NewListUserApartments(store).Handle(t.Context(), userA)
	require.NoError(t, err)
	assert.Len(t, listed, 1)
}

func TestInviteAcceptAndReplayAgainstPostgres(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "membership")
	store := postgres.NewRepository(pool)
	tx := platformpg.NewTxManager(pool)
	clock := fixedClock{now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}

	require.NoError(t, app.NewClaimOwner(store, tx).Handle(t.Context(), apartmentA, userA, "resident", 5))
	invite, err := app.NewCreateInvite(store, tx, premiumNone{}, clock, fixedCode{code: "live-in-code"}).
		Handle(t.Context(), apartmentA, userA, "counterparty")
	require.NoError(t, err)

	accept := app.NewAcceptInvite(store, tx, premiumNone{}, clock)
	got, err := accept.Handle(t.Context(), invite.Code, userB)
	require.NoError(t, err)
	assert.Equal(t, domain.RoleTenant, got.Role)
	assert.True(t, got.Owner)

	replay, err := accept.Handle(t.Context(), invite.Code, userB)
	require.NoError(t, err)
	assert.Equal(t, got.UserID, replay.UserID)

	inviter, err := app.NewAuthorize(store).Handle(t.Context(), apartmentA, userA)
	require.NoError(t, err)
	assert.Equal(t, domain.RoleLandlord, inviter.Role)

	members, err := app.NewListMembers(store).Handle(t.Context(), apartmentA)
	require.NoError(t, err)
	assert.Len(t, members, 2)
}

func TestPreviewInviteAgainstPostgres(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "membership")
	store := postgres.NewRepository(pool)
	tx := platformpg.NewTxManager(pool)
	clock := fixedClock{now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}

	require.NoError(t, app.NewClaimOwner(store, tx).Handle(t.Context(), apartmentA, userA, "landlord", 5))
	invite, err := app.NewCreateInvite(store, tx, premiumNone{}, clock, fixedCode{code: "preview-code"}).
		Handle(t.Context(), apartmentA, userA, "counterparty")
	require.NoError(t, err)

	got, err := app.NewPreviewInvite(store, clock).Handle(t.Context(), invite.Code, userB)
	require.NoError(t, err)
	assert.Equal(t, invite.ApartmentID, got.ApartmentID)
	assert.Equal(t, domain.RoleTenant, got.InvitedRole)
	assert.Equal(t, domain.InviteCounterparty, got.Kind)

	_, err = app.NewAuthorize(store).Handle(t.Context(), apartmentA, userB)
	require.ErrorIs(t, err, domain.ErrNotMember)

	require.NoError(t, store.ExpireInvite(t.Context(), invite.Code, clock.now.Add(-time.Hour)))
	_, err = app.NewPreviewInvite(store, clock).Handle(t.Context(), invite.Code, userB)
	require.ErrorIs(t, err, domain.ErrInviteExpired)
}

func TestExpiredInviteLeavesPostgresMembership(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "membership")
	store := postgres.NewRepository(pool)
	tx := platformpg.NewTxManager(pool)
	created := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

	require.NoError(t, app.NewClaimOwner(store, tx).Handle(t.Context(), apartmentA, userA, "landlord", 5))
	invite, err := app.NewCreateInvite(store, tx, premiumNone{}, fixedClock{now: created}, fixedCode{code: "stale-code"}).
		Handle(t.Context(), apartmentA, userA, "counterparty")
	require.NoError(t, err)
	require.NoError(t, store.ExpireInvite(t.Context(), invite.Code, created.Add(-time.Hour)))

	_, err = app.NewAcceptInvite(store, tx, premiumNone{}, fixedClock{now: created}).Handle(t.Context(), invite.Code, userB)
	require.ErrorIs(t, err, domain.ErrInviteExpired)
	_, err = app.NewAuthorize(store).Handle(t.Context(), apartmentA, userB)
	require.ErrorIs(t, err, domain.ErrNotMember)
}

func TestSameSidePremiumAndOwnerTransferAgainstPostgres(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "membership")
	store := postgres.NewRepository(pool)
	tx := platformpg.NewTxManager(pool)
	clock := fixedClock{now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}

	require.NoError(t, app.NewClaimOwner(store, tx).Handle(t.Context(), apartmentA, userA, "landlord", 5))
	_, err := app.NewCreateInvite(store, tx, premiumNone{}, clock, fixedCode{code: "base-code"}).
		Handle(t.Context(), apartmentA, userA, "same_side")
	require.ErrorIs(t, err, domain.ErrPremiumRequired)

	invite, err := app.NewCreateInvite(store, tx, premiumAll{}, clock, fixedCode{code: "premium-code"}).
		Handle(t.Context(), apartmentA, userA, "same_side")
	require.NoError(t, err)
	got, err := app.NewAcceptInvite(store, tx, premiumAll{}, clock).Handle(t.Context(), invite.Code, userB)
	require.NoError(t, err)
	assert.False(t, got.Owner)

	require.NoError(t, app.NewTransferOwnership(store, tx).Handle(t.Context(), apartmentA, userA, userB))
	prev, err := app.NewAuthorize(store).Handle(t.Context(), apartmentA, userA)
	require.NoError(t, err)
	assert.False(t, prev.Owner)
	next, err := app.NewAuthorize(store).Handle(t.Context(), apartmentA, userB)
	require.NoError(t, err)
	assert.True(t, next.Owner)

	require.NoError(t, app.NewRemoveMember(store, tx).Handle(t.Context(), apartmentA, userB, userA))
	_, err = app.NewAuthorize(store).Handle(t.Context(), apartmentA, userA)
	require.ErrorIs(t, err, domain.ErrNotMember)
}

func TestSchemaRejectsInviteWithMismatchedRoleSide(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "membership")
	_, err := pool.Exec(t.Context(), `
		INSERT INTO invites (code, apartment_id, kind, invited_role, invited_side, created_by, created_at, expires_at)
		VALUES ('bad', $1, 'counterparty', 'tenant', 'landlord', $2, now(), now() + interval '7 days')`,
		apartmentA, userA)
	require.Error(t, err)
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	assert.Equal(t, "23514", pgErr.Code)
}

func TestCloseTenantSideAgainstPostgres(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "membership")
	store := postgres.NewRepository(pool)
	tx := platformpg.NewTxManager(pool)
	clock := fixedClock{now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}

	require.NoError(t, app.NewClaimOwner(store, tx).Handle(t.Context(), apartmentA, userA, "landlord", 5))
	invite, err := app.NewCreateInvite(store, tx, premiumNone{}, clock, fixedCode{code: "tenant-code"}).
		Handle(t.Context(), apartmentA, userA, "counterparty")
	require.NoError(t, err)
	_, err = app.NewAcceptInvite(store, tx, premiumNone{}, clock).Handle(t.Context(), invite.Code, userB)
	require.NoError(t, err)

	same, err := app.NewCreateInvite(store, tx, premiumAll{}, clock, fixedCode{code: "co-tenant"}).
		Handle(t.Context(), apartmentA, userB, "same_side")
	require.NoError(t, err)
	_, err = app.NewAcceptInvite(store, tx, premiumAll{}, clock).Handle(t.Context(), same.Code, userC)
	require.NoError(t, err)

	require.NoError(t, app.NewCloseTenantSide(store, tx).Handle(t.Context(), apartmentA, userA))

	_, err = app.NewAuthorize(store).Handle(t.Context(), apartmentA, userB)
	require.ErrorIs(t, err, domain.ErrNotMember)
	_, err = app.NewAuthorize(store).Handle(t.Context(), apartmentA, userC)
	require.ErrorIs(t, err, domain.ErrNotMember)

	landlord, err := app.NewAuthorize(store).Handle(t.Context(), apartmentA, userA)
	require.NoError(t, err)
	assert.Equal(t, domain.RoleLandlord, landlord.Role)
	assert.Equal(t, domain.DefaultTenantGeneration+1, landlord.TenantGeneration)

	var generation int
	err = pool.QueryRow(t.Context(), `SELECT generation FROM sides WHERE apartment_id = $1 AND side = 'tenant'`, apartmentA).
		Scan(&generation)
	require.NoError(t, err)
	assert.Equal(t, domain.DefaultTenantGeneration+1, generation)

	var tenantMembers int
	err = pool.QueryRow(t.Context(), `SELECT count(*) FROM memberships WHERE apartment_id = $1 AND side = 'tenant'`, apartmentA).
		Scan(&tenantMembers)
	require.NoError(t, err)
	assert.Equal(t, 0, tenantMembers)

	_, err = app.NewAcceptInvite(store, tx, premiumNone{}, clock).Handle(t.Context(), invite.Code, userB)
	require.ErrorIs(t, err, domain.ErrInviteNotFound)

	require.NoError(t, app.NewCloseTenantSide(store, tx).Handle(t.Context(), apartmentA, userA))
	err = pool.QueryRow(t.Context(), `SELECT generation FROM sides WHERE apartment_id = $1 AND side = 'tenant'`, apartmentA).
		Scan(&generation)
	require.NoError(t, err)
	assert.Equal(t, domain.DefaultTenantGeneration+1, generation)

	next, err := app.NewCreateInvite(store, tx, premiumNone{}, clock, fixedCode{code: "next-tenant"}).
		Handle(t.Context(), apartmentA, userA, "counterparty")
	require.NoError(t, err)
	joined, err := app.NewAcceptInvite(store, tx, premiumNone{}, clock).Handle(t.Context(), next.Code, userB)
	require.NoError(t, err)
	assert.True(t, joined.Owner)
	opened, err := app.NewAuthorize(store).Handle(t.Context(), apartmentA, userB)
	require.NoError(t, err)
	assert.Equal(t, domain.DefaultTenantGeneration+1, opened.TenantGeneration)
}

func TestCloseTenantSideRejectsNonOwnerAgainstPostgres(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "membership")
	store := postgres.NewRepository(pool)
	tx := platformpg.NewTxManager(pool)
	clock := fixedClock{now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}

	require.NoError(t, app.NewClaimOwner(store, tx).Handle(t.Context(), apartmentA, userA, "landlord", 5))
	invite, err := app.NewCreateInvite(store, tx, premiumNone{}, clock, fixedCode{code: "keep-tenant"}).
		Handle(t.Context(), apartmentA, userA, "counterparty")
	require.NoError(t, err)
	_, err = app.NewAcceptInvite(store, tx, premiumNone{}, clock).Handle(t.Context(), invite.Code, userB)
	require.NoError(t, err)

	err = app.NewCloseTenantSide(store, tx).Handle(t.Context(), apartmentA, userB)
	require.ErrorIs(t, err, domain.ErrWrongSide)

	still, err := app.NewAuthorize(store).Handle(t.Context(), apartmentA, userB)
	require.NoError(t, err)
	assert.Equal(t, domain.DefaultTenantGeneration, still.TenantGeneration)
}

func TestCrossSideAcceptRejectedAgainstPostgres(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "membership")
	store := postgres.NewRepository(pool)
	tx := platformpg.NewTxManager(pool)
	clock := fixedClock{now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)}
	require.NoError(t, app.NewClaimOwner(store, tx).Handle(t.Context(), apartmentA, userB, "tenant", 5))

	invite, err := app.NewCreateInvite(store, tx, premiumNone{}, clock, fixedCode{code: "cross-code"}).
		Handle(t.Context(), apartmentA, userB, "counterparty")
	require.NoError(t, err)
	_, err = app.NewAcceptInvite(store, tx, premiumNone{}, clock).Handle(t.Context(), invite.Code, userB)
	require.ErrorIs(t, err, domain.ErrAlreadyMember)

	got, err := app.NewAcceptInvite(store, tx, premiumNone{}, clock).Handle(t.Context(), invite.Code, userC)
	require.NoError(t, err)
	assert.Equal(t, domain.RoleLandlord, got.Role)
	assert.True(t, got.Owner)
}
