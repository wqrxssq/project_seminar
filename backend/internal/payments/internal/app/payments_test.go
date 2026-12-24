package app_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/payments/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/payments/internal/domain"
)

const (
	apartmentA = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	userTenant = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	userLord   = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	userOut    = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
	objectID   = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"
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
				{UserID: userLord, Role: domain.RoleLandlord},
				{UserID: userTenant, Role: domain.RoleTenant},
			},
		},
	}
}

func TestReceiptLeavesTwoSidedMonthOpenUntilLandlordConfirms(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	members := twoSides()
	_, err := app.NewAttachReceipt(store, members, stubMedia{id: objectID}, passthroughTx{}).
		Handle(t.Context(), userTenant, apartmentA, "2026-12", "application/pdf", 4)
	require.NoError(t, err)
	require.NoError(t, app.NewCommitReceipt(store, passthroughTx{}).HandleCommitted(t.Context(), objectID))

	got, err := app.NewGetPayment(store, members).Handle(t.Context(), userLord, apartmentA, "2026-12")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusReceiptAttached, got.Status)
	assert.Equal(t, domain.ObjectID(objectID), got.ReceiptObjectID)

	_, err = app.NewSubmitPayment(store, members, passthroughTx{}, &memEvents{}, frozenClock{}).
		Handle(t.Context(), userTenant, apartmentA, "2026-12")
	require.ErrorIs(t, err, domain.ErrTwoSides)

	_, err = app.NewConfirmPayment(store, members, passthroughTx{}, &memEvents{}, frozenClock{}).
		Handle(t.Context(), userTenant, apartmentA, "2026-12")
	require.ErrorIs(t, err, domain.ErrCannotConfirm)

	events := &memEvents{}
	closed, err := app.NewConfirmPayment(store, members, passthroughTx{}, events, frozenClock{}).
		Handle(t.Context(), userLord, apartmentA, "2026-12")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusConfirmed, closed.Status)
	require.Len(t, events.settled, 1)
}

func TestOneSideSubmitClosesWithoutReceipt(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	members := stubMembership{
		roles: map[string]domain.Role{apartmentA + "/" + userTenant: domain.RoleTenant},
		members: map[domain.ApartmentID][]domain.Member{
			apartmentA: {{UserID: userTenant, Role: domain.RoleTenant}},
		},
	}
	events := &memEvents{}
	closed, err := app.NewSubmitPayment(store, members, passthroughTx{}, events, frozenClock{}).
		Handle(t.Context(), userTenant, apartmentA, "2026-12")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusConfirmed, closed.Status)
	require.Len(t, events.settled, 1)

	_, err = app.NewGetPayment(store, members).Handle(t.Context(), userOut, apartmentA, "2026-12")
	require.ErrorIs(t, err, domain.ErrNotMember)
}
