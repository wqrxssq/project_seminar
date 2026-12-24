package app_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/domain"
)

const (
	apartmentA = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	userTenant = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	userLord   = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	userOut    = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
	meterID    = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"
	objectID   = "ffffffff-ffff-4fff-8fff-ffffffffffff"
)

func twoSides() stubMembership {
	apt := domain.ApartmentID(apartmentA)
	return stubMembership{
		roles: map[string]domain.Role{
			apartmentA + "/" + userTenant: domain.RoleTenant,
			apartmentA + "/" + userLord:   domain.RoleLandlord,
		},
		members: map[domain.ApartmentID][]domain.Member{
			apt: {
				{UserID: domain.UserID(userLord), Role: domain.RoleLandlord},
				{UserID: domain.UserID(userTenant), Role: domain.RoleTenant},
			},
		},
	}
}

func TestCreateAndListMetersForBothSides(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	members := twoSides()
	events := &memEvents{}
	create := app.NewCreateMeter(store, members, stubIDs{id: meterID}, passthroughTx{}, events)

	got, err := create.Handle(t.Context(), userLord, apartmentA, "custom", "отопление")
	require.NoError(t, err)
	assert.Equal(t, "отопление", got.Name)
	require.Len(t, events.meters, 1)

	listed, err := app.NewListMeters(store, members).Handle(t.Context(), userTenant, apartmentA)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Equal(t, got, listed[0])

	_, err = app.NewListMeters(store, members).Handle(t.Context(), userOut, apartmentA)
	require.ErrorIs(t, err, domain.ErrNotMember)
}

func TestPutReadingWithoutPhotoCommitsAndTenantOnly(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	members := twoSides()
	events := &memEvents{}
	meter := domain.Meter{ID: meterID, ApartmentID: apartmentA, Kind: domain.KindElectricity}
	require.NoError(t, store.InsertMeter(t.Context(), meter))

	put := app.NewPutReading(store, members, stubMedia{}, passthroughTx{}, events)
	_, err := put.Handle(t.Context(), userLord, apartmentA, meterID, "2026-12", 10, "2026-12-02", nil)
	require.ErrorIs(t, err, domain.ErrCannotSubmit)

	got, err := put.Handle(t.Context(), userTenant, apartmentA, meterID, "2026-12", 10, "2026-12-02", nil)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusCommitted(), got.Reading.Status)
	require.Len(t, events.readings, 1)

	again, err := put.Handle(t.Context(), userTenant, apartmentA, meterID, "2026-12", 11, "2026-12-03", nil)
	require.NoError(t, err)
	assert.InDelta(t, 11, again.Reading.Value, 0)

	listed, err := app.NewListReadings(store, members).Handle(t.Context(), userLord, apartmentA, meterID)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.InDelta(t, 11, listed[0].Value, 0)
}

func TestPutReadingPhotoStaysPendingUntilCommit(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	members := twoSides()
	events := &memEvents{}
	require.NoError(t, store.InsertMeter(t.Context(), domain.Meter{ID: meterID, ApartmentID: apartmentA, Kind: domain.KindGas}))
	put := app.NewPutReading(store, members, stubMedia{objectID: objectID}, passthroughTx{}, events)

	first, err := put.Handle(t.Context(), userTenant, apartmentA, meterID, "2026-12", 7, "2026-12-01", nil)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusCommitted(), first.Reading.Status)

	photo := &domain.PhotoIntent{ContentType: "image/jpeg", ByteSize: 32}
	pending, err := put.Handle(t.Context(), userTenant, apartmentA, meterID, "2026-12", 8, "2026-12-04", photo)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusAwaiting(), pending.Reading.Status)
	require.NotNil(t, pending.Upload)

	current, err := app.NewGetReading(store, members).Handle(t.Context(), userLord, apartmentA, meterID, "2026-12")
	require.NoError(t, err)
	assert.InDelta(t, 7, current.Value, 0)

	_, err = put.Handle(t.Context(), userTenant, apartmentA, meterID, "2026-12", 9, "2026-12-05", &domain.PhotoIntent{ContentType: "application/pdf", ByteSize: 10})
	require.ErrorIs(t, err, domain.ErrPhotoType)
	current, err = app.NewGetReading(store, members).Handle(t.Context(), userLord, apartmentA, meterID, "2026-12")
	require.NoError(t, err)
	assert.InDelta(t, 7, current.Value, 0)

	commit := app.NewCommitPhoto(store, passthroughTx{}, events)
	require.NoError(t, commit.HandleRejected(t.Context(), objectID))
	current, err = app.NewGetReading(store, members).Handle(t.Context(), userLord, apartmentA, meterID, "2026-12")
	require.NoError(t, err)
	assert.InDelta(t, 7, current.Value, 0)

	pending, err = put.Handle(t.Context(), userTenant, apartmentA, meterID, "2026-12", 8, "2026-12-04", photo)
	require.NoError(t, err)
	require.NoError(t, commit.HandleCommitted(t.Context(), objectID, apartmentA))
	current, err = app.NewGetReading(store, members).Handle(t.Context(), userLord, apartmentA, meterID, "2026-12")
	require.NoError(t, err)
	assert.InDelta(t, 8, current.Value, 0)
	assert.Equal(t, domain.ObjectID(objectID), current.PhotoObjectID)
}

func TestAuthorizeFailureDoesNotReturnMeters(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	members := stubMembership{authErr: errors.New("membership down")}
	_, err := app.NewListMeters(store, members).Handle(t.Context(), userLord, apartmentA)
	require.Error(t, err)
	require.NotErrorIs(t, err, domain.ErrNotMember)
}
