package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

func TestNewApartmentStartsProvisioning(t *testing.T) {
	t.Parallel()
	id, err := domain.ParseApartmentID("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	require.NoError(t, err)

	apt, err := domain.NewApartment(id)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusProvisioning, apt.Status)

	active, err := apt.Activate()
	require.NoError(t, err)
	assert.Equal(t, domain.StatusActive, active.Status)

	_, err = active.Activate()
	require.ErrorIs(t, err, domain.ErrApartmentNotFound)
}

func TestParseRole(t *testing.T) {
	t.Parallel()
	for _, role := range []string{"landlord", "tenant", "resident"} {
		got, err := domain.ParseRole(role)
		require.NoError(t, err)
		assert.Equal(t, domain.Role(role), got)
	}
	_, err := domain.ParseRole("owner")
	require.ErrorIs(t, err, domain.ErrInvalidRole)
}

func TestNewRoomRejectsBlankName(t *testing.T) {
	t.Parallel()
	roomID, err := domain.ParseRoomID("11111111-1111-4111-8111-111111111111")
	require.NoError(t, err)
	apartmentID, err := domain.ParseApartmentID("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	require.NoError(t, err)

	_, err = domain.NewRoom(roomID, apartmentID, "   ")
	require.ErrorIs(t, err, domain.ErrInvalidName)

	got, err := domain.NewRoom(roomID, apartmentID, "  Кухня  ")
	require.NoError(t, err)
	assert.Equal(t, "Кухня", got.Name)
}

func TestApplianceBindsRoomOfSameApartment(t *testing.T) {
	t.Parallel()
	apartmentID, err := domain.ParseApartmentID("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	require.NoError(t, err)
	otherID, err := domain.ParseApartmentID("bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb")
	require.NoError(t, err)
	roomID, err := domain.ParseRoomID("11111111-1111-4111-8111-111111111111")
	require.NoError(t, err)
	applianceID, err := domain.ParseApplianceID("22222222-2222-4222-8222-222222222222")
	require.NoError(t, err)

	room, err := domain.NewRoom(roomID, apartmentID, "Кухня")
	require.NoError(t, err)

	bound, err := domain.NewAppliance(applianceID, apartmentID, "Плита", &room)
	require.NoError(t, err)
	require.NotNil(t, bound.RoomID)
	assert.Equal(t, roomID, *bound.RoomID)

	loose, err := domain.NewAppliance(applianceID, apartmentID, "Пылесос", nil)
	require.NoError(t, err)
	assert.Nil(t, loose.RoomID)

	foreign, err := domain.NewRoom(roomID, otherID, "Кухня")
	require.NoError(t, err)
	_, err = domain.NewAppliance(applianceID, apartmentID, "Плита", &foreign)
	require.ErrorIs(t, err, domain.ErrRoomNotFound)
}
