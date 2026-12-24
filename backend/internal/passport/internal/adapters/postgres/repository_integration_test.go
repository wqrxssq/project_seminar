//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/pgtest"
)

const apartmentID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"

func TestApartmentLifecycle(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "passport")
	repo := postgres.NewRepository(pool)
	id, err := domain.ParseApartmentID(apartmentID)
	require.NoError(t, err)

	apt, err := domain.NewApartment(id)
	require.NoError(t, err)
	require.NoError(t, repo.Insert(t.Context(), apt))

	got, err := repo.Get(t.Context(), id)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusProvisioning, got.Status)

	listed, err := repo.ListActiveByIDs(t.Context(), []domain.ApartmentID{id})
	require.NoError(t, err)
	assert.Empty(t, listed)

	require.NoError(t, repo.Activate(t.Context(), id))
	require.NoError(t, repo.Activate(t.Context(), id))
	got, err = repo.Get(t.Context(), id)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusActive, got.Status)

	listed, err = repo.ListActiveByIDs(t.Context(), []domain.ApartmentID{id})
	require.NoError(t, err)
	require.Len(t, listed, 1)

	ids, err := repo.ListActiveIDs(t.Context())
	require.NoError(t, err)
	assert.Contains(t, ids, id)
}

func TestDeleteProvisioningLeavesActive(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "passport")
	repo := postgres.NewRepository(pool)
	id, err := domain.ParseApartmentID(apartmentID)
	require.NoError(t, err)
	apt, err := domain.NewApartment(id)
	require.NoError(t, err)
	require.NoError(t, repo.Insert(t.Context(), apt))
	require.NoError(t, repo.Activate(t.Context(), id))
	require.NoError(t, repo.DeleteProvisioning(t.Context(), id))

	_, err = repo.Get(t.Context(), id)
	require.NoError(t, err)
}

func TestSchemaRejectsUnknownStatus(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "passport")
	_, err := pool.Exec(t.Context(), `INSERT INTO apartments (id, status) VALUES ($1, 'closed')`, apartmentID)
	require.Error(t, err)
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	assert.Equal(t, "23514", pgErr.Code)
}

func TestGetMissingApartment(t *testing.T) {
	t.Parallel()
	repo := postgres.NewRepository(pgtest.New(t, "passport"))
	_, err := repo.Get(t.Context(), apartmentID)
	require.ErrorIs(t, err, app.ErrNotFound)
}

func TestRoomsAndAppliancesRoundTrip(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "passport")
	repo := postgres.NewRepository(pool)
	aptID, err := domain.ParseApartmentID(apartmentID)
	require.NoError(t, err)
	apt, err := domain.NewApartment(aptID)
	require.NoError(t, err)
	require.NoError(t, repo.Insert(t.Context(), apt))
	require.NoError(t, repo.Activate(t.Context(), aptID))

	roomID, err := domain.ParseRoomID("11111111-1111-4111-8111-111111111111")
	require.NoError(t, err)
	room, err := domain.NewRoom(roomID, aptID, "Кухня")
	require.NoError(t, err)
	require.NoError(t, repo.InsertRoom(t.Context(), room))

	applianceID, err := domain.ParseApplianceID("22222222-2222-4222-8222-222222222222")
	require.NoError(t, err)
	bound, err := domain.NewAppliance(applianceID, aptID, "Плита", &room)
	require.NoError(t, err)
	require.NoError(t, repo.InsertAppliance(t.Context(), bound))

	rooms, err := repo.ListRooms(t.Context(), aptID)
	require.NoError(t, err)
	require.Len(t, rooms, 1)
	assert.Equal(t, "Кухня", rooms[0].Name)

	appliances, err := repo.ListAppliances(t.Context(), aptID)
	require.NoError(t, err)
	require.Len(t, appliances, 1)
	require.NotNil(t, appliances[0].RoomID)
	assert.Equal(t, roomID, *appliances[0].RoomID)

	renamed, err := room.Rename("Столовая")
	require.NoError(t, err)
	require.NoError(t, repo.UpdateRoom(t.Context(), renamed))
	gotRoom, err := repo.GetRoom(t.Context(), aptID, roomID)
	require.NoError(t, err)
	assert.Equal(t, "Столовая", gotRoom.Name)

	unbound, err := bound.Rewrite("Плита", nil)
	require.NoError(t, err)
	require.NoError(t, repo.UpdateAppliance(t.Context(), unbound))
	gotAppliance, err := repo.GetAppliance(t.Context(), aptID, applianceID)
	require.NoError(t, err)
	assert.Nil(t, gotAppliance.RoomID)
}

func TestSchemaRejectsBlankRoomName(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "passport")
	repo := postgres.NewRepository(pool)
	aptID, err := domain.ParseApartmentID(apartmentID)
	require.NoError(t, err)
	apt, err := domain.NewApartment(aptID)
	require.NoError(t, err)
	require.NoError(t, repo.Insert(t.Context(), apt))

	_, err = pool.Exec(t.Context(), `INSERT INTO rooms (id, apartment_id, name) VALUES ($1, $2, '  ')`,
		"11111111-1111-4111-8111-111111111111", apartmentID)
	require.Error(t, err)
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	assert.Equal(t, "23514", pgErr.Code)
}

func TestSchemaRejectsApplianceRoomFromAnotherApartment(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "passport")
	repo := postgres.NewRepository(pool)

	firstID, err := domain.ParseApartmentID(apartmentID)
	require.NoError(t, err)
	first, err := domain.NewApartment(firstID)
	require.NoError(t, err)
	require.NoError(t, repo.Insert(t.Context(), first))

	secondRaw := "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	secondID, err := domain.ParseApartmentID(secondRaw)
	require.NoError(t, err)
	second, err := domain.NewApartment(secondID)
	require.NoError(t, err)
	require.NoError(t, repo.Insert(t.Context(), second))

	roomID, err := domain.ParseRoomID("11111111-1111-4111-8111-111111111111")
	require.NoError(t, err)
	room, err := domain.NewRoom(roomID, firstID, "Кухня")
	require.NoError(t, err)
	require.NoError(t, repo.InsertRoom(t.Context(), room))

	_, err = pool.Exec(t.Context(),
		`INSERT INTO appliances (id, apartment_id, room_id, name) VALUES ($1, $2, $3, 'Плита')`,
		"22222222-2222-4222-8222-222222222222", secondRaw, string(roomID))
	require.Error(t, err)
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	assert.Equal(t, "23503", pgErr.Code)
}

func TestGetMissingRoom(t *testing.T) {
	t.Parallel()
	repo := postgres.NewRepository(pgtest.New(t, "passport"))
	_, err := repo.GetRoom(t.Context(), apartmentID, "11111111-1111-4111-8111-111111111111")
	require.ErrorIs(t, err, app.ErrNotFound)
}
