package app_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/domain"
)

const (
	apartmentA = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	userTenant = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	userLord   = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
)

func twoSides() stubMembership {
	return stubMembership{
		roles: map[string]domain.Role{
			apartmentA + "/" + userTenant: domain.RoleTenant,
			apartmentA + "/" + userLord:   domain.RoleLandlord,
		},
		members: []domain.Member{
			{UserID: userLord, Role: domain.RoleLandlord},
			{UserID: userTenant, Role: domain.RoleTenant},
		},
	}
}

func TestBasePlanHidesFeedAndPremiumKeepsReplacementText(t *testing.T) {
	t.Parallel()
	store := &memStore{}
	inbox := app.NewInbox(store, &stubIDs{}, frozenClock{}, passthroughTx{})
	require.NoError(t, inbox.ApplianceReplaced(t.Context(), apartmentA, "Холодильник", "evt-1"))

	_, err := app.NewListHistory(store, twoSides(), stubPremium{users: map[domain.UserID]bool{}}).
		Handle(t.Context(), userLord, apartmentA)
	require.ErrorIs(t, err, domain.ErrPremiumRequired)

	listed, err := app.NewListHistory(store, twoSides(), stubPremium{users: map[domain.UserID]bool{userLord: true}}).
		Handle(t.Context(), userTenant, apartmentA)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Equal(t, "Замена техники: Холодильник", listed[0].Text)

	landlordOnly := stubMembership{
		roles:   map[string]domain.Role{apartmentA + "/" + userLord: domain.RoleLandlord},
		members: []domain.Member{{UserID: userLord, Role: domain.RoleLandlord}},
	}
	listed, err = app.NewListHistory(store, landlordOnly, stubPremium{users: map[domain.UserID]bool{userLord: true}}).
		Handle(t.Context(), userLord, apartmentA)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Equal(t, "Замена техники: Холодильник", listed[0].Text)
}
