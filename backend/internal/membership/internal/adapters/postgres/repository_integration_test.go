//go:build integration

package postgres_test

import (
	"errors"
	"testing"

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
)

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
