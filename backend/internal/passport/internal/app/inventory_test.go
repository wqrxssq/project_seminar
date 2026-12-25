package app_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

const (
	roomID      = "11111111-1111-4111-8111-111111111111"
	applianceID = "22222222-2222-4222-8222-222222222222"
)

func seedApartment(t *testing.T) (*memStore, *fakeMembership) {
	t.Helper()
	store := newMemStore()
	members := newFakeMembership()
	_, err := app.NewCreateApartment(store, members, allowAll{limit: 1000}, fixedIDs{id: apartmentID}, immediateTx{}).
		Handle(t.Context(), userA, "landlord")
	require.NoError(t, err)
	members.addMember(apartmentID, userB, domain.RoleTenant)
	return store, members
}

func TestCreateRoomAndApplianceVisibleToOtherSide(t *testing.T) {
	t.Parallel()
	store, members := seedApartment(t)
	ids := fixedIDs{id: apartmentID}

	room, err := app.NewCreateRoom(store, members, ids).Handle(t.Context(), userA, apartmentID, "Кухня")
	require.NoError(t, err)
	assert.Equal(t, "Кухня", room.Name)

	appliance, err := app.NewCreateAppliance(store, members, ids).Handle(t.Context(), userB, apartmentID, "Плита", roomID)
	require.NoError(t, err)
	require.NotNil(t, appliance.RoomID)
	assert.Equal(t, domain.RoomID(roomID), *appliance.RoomID)

	got, err := app.NewGetApartment(store, members).Handle(t.Context(), userB, apartmentID)
	require.NoError(t, err)
	require.Len(t, got.Rooms, 1)
	assert.Equal(t, "Кухня", got.Rooms[0].Name)
	require.Len(t, got.Appliances, 1)
	require.NotNil(t, got.Appliances[0].RoomID)
	assert.Equal(t, domain.RoomID(roomID), *got.Appliances[0].RoomID)
}

func TestCreateApplianceWithoutRoomSitsOnApartment(t *testing.T) {
	t.Parallel()
	store, members := seedApartment(t)

	got, err := app.NewCreateAppliance(store, members, fixedIDs{id: apartmentID}).
		Handle(t.Context(), userA, apartmentID, "Пылесос", "")
	require.NoError(t, err)
	assert.Nil(t, got.RoomID)
}

func TestUpdateRoomAndAppliance(t *testing.T) {
	t.Parallel()
	store, members := seedApartment(t)
	ids := fixedIDs{id: apartmentID}

	_, err := app.NewCreateRoom(store, members, ids).Handle(t.Context(), userA, apartmentID, "Кухня")
	require.NoError(t, err)
	_, err = app.NewCreateAppliance(store, members, ids).Handle(t.Context(), userA, apartmentID, "Плита", roomID)
	require.NoError(t, err)

	renamed, err := app.NewUpdateRoom(store, members).Handle(t.Context(), userB, apartmentID, roomID, "Столовая")
	require.NoError(t, err)
	assert.Equal(t, "Столовая", renamed.Name)

	moved, err := app.NewUpdateAppliance(store, members).Handle(t.Context(), userB, apartmentID, applianceID, "Плита", "")
	require.NoError(t, err)
	assert.Nil(t, moved.RoomID)

	got, err := app.NewGetApartment(store, members).Handle(t.Context(), userA, apartmentID)
	require.NoError(t, err)
	assert.Equal(t, "Столовая", got.Rooms[0].Name)
	assert.Nil(t, got.Appliances[0].RoomID)
}

func TestReplaceApplianceEmitsFactAndEditDoesNot(t *testing.T) {
	t.Parallel()
	store, members := seedApartment(t)
	ids := fixedIDs{id: apartmentID}
	_, err := app.NewCreateAppliance(store, members, ids).Handle(t.Context(), userA, apartmentID, "Плита", "")
	require.NoError(t, err)

	events := &memEvents{}
	replaced, err := app.NewReplaceAppliance(store, members, immediateTx{}, events).
		Handle(t.Context(), userB, apartmentID, applianceID, "Холодильник", "")
	require.NoError(t, err)
	assert.Equal(t, "Холодильник", replaced.Name)
	require.Len(t, events.replaced, 1)
	assert.Equal(t, "Холодильник", events.replaced[0].Name)

	_, err = app.NewUpdateAppliance(store, members).Handle(t.Context(), userA, apartmentID, applianceID, "Плита новая", "")
	require.NoError(t, err)
	assert.Len(t, events.replaced, 1)
}

func TestInventoryHidesDataWithoutMembership(t *testing.T) {
	t.Parallel()
	store, members := seedApartment(t)
	ids := fixedIDs{id: apartmentID}
	stranger := "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"

	_, err := app.NewCreateRoom(store, members, ids).Handle(t.Context(), stranger, apartmentID, "Кухня")
	require.ErrorIs(t, err, domain.ErrNotMember)

	_, err = app.NewCreateAppliance(store, members, ids).Handle(t.Context(), stranger, apartmentID, "Плита", "")
	require.ErrorIs(t, err, domain.ErrNotMember)
}

func TestInventoryUnknownApartmentIsNotFound(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	members := newFakeMembership()
	missing := "ffffffff-ffff-4fff-8fff-ffffffffffff"

	_, err := app.NewCreateRoom(store, members, fixedIDs{id: apartmentID}).Handle(t.Context(), userA, missing, "Кухня")
	require.ErrorIs(t, err, domain.ErrApartmentNotFound)
}

func TestCreateRoomRejectsBlankName(t *testing.T) {
	t.Parallel()
	store, members := seedApartment(t)

	_, err := app.NewCreateRoom(store, members, fixedIDs{id: apartmentID}).Handle(t.Context(), userA, apartmentID, "  ")
	require.ErrorIs(t, err, domain.ErrInvalidName)
}

func TestCreateApplianceUnknownRoomIsNotFound(t *testing.T) {
	t.Parallel()
	store, members := seedApartment(t)

	_, err := app.NewCreateAppliance(store, members, fixedIDs{id: apartmentID}).
		Handle(t.Context(), userA, apartmentID, "Плита", roomID)
	require.ErrorIs(t, err, domain.ErrRoomNotFound)
}

func TestUpdateUnknownRoomIsNotFound(t *testing.T) {
	t.Parallel()
	store, members := seedApartment(t)

	_, err := app.NewUpdateRoom(store, members).Handle(t.Context(), userA, apartmentID, roomID, "Кухня")
	require.ErrorIs(t, err, domain.ErrRoomNotFound)
}

func TestListApartmentsIncludesRooms(t *testing.T) {
	t.Parallel()
	store, members := seedApartment(t)
	_, err := app.NewCreateRoom(store, members, fixedIDs{id: apartmentID}).Handle(t.Context(), userA, apartmentID, "Кухня")
	require.NoError(t, err)

	listed, err := app.NewListApartments(store, members).Handle(t.Context(), userB)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	require.Len(t, listed[0].Rooms, 1)
	assert.Equal(t, "Кухня", listed[0].Rooms[0].Name)
}
