package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
)

func TestBaseAndPremiumCaps(t *testing.T) {
	t.Parallel()

	base := domain.Base()
	assert.Equal(t, domain.PlanBase, base.Plan)
	assert.Equal(t, 1, base.ApartmentLimit)
	assert.Equal(t, domain.MonthlyPriceRUB, base.MonthlyPriceRUB)
	assert.GreaterOrEqual(t, base.MonthlyPriceRUB, 199)
	assert.LessOrEqual(t, base.MonthlyPriceRUB, 499)
	assert.True(t, base.ExpiresAt.IsZero())

	premium := domain.Premium()
	assert.Equal(t, domain.PlanPremium, premium.Plan)
	assert.Equal(t, 5, premium.ApartmentLimit)
	assert.Equal(t, domain.MonthlyPriceRUB, premium.MonthlyPriceRUB)
}

func TestPremiumExpiresAfterOneMonth(t *testing.T) {
	t.Parallel()

	granted := time.Date(2026, 1, 31, 12, 0, 0, 0, time.UTC)
	expires := domain.NextExpiry(granted)
	assert.Equal(t, time.Date(2026, 2, 28, 12, 0, 0, 0, time.UTC), expires)

	active := domain.Record{Plan: domain.PlanPremium, ExpiresAt: expires}
	assert.True(t, active.Active(expires.Add(-time.Second)))
	assert.Equal(t, domain.PlanPremium, active.Effective(expires.Add(-time.Second)).Plan)
	assert.False(t, active.Active(expires))
	assert.Equal(t, domain.Base(), active.Effective(expires))

	renewed := domain.RenewFrom(expires.Add(-24*time.Hour), expires)
	assert.Equal(t, domain.NextExpiry(expires), renewed)
	fromExpired := domain.RenewFrom(expires.Add(time.Hour), expires)
	assert.Equal(t, domain.NextExpiry(expires.Add(time.Hour)), fromExpired)
}

func TestParseStoreAndReceipt(t *testing.T) {
	t.Parallel()

	store, err := domain.ParseStore("app_store")
	require.NoError(t, err)
	assert.Equal(t, domain.StoreAppStore, store)

	_, err = domain.ParseStore("stripe")
	require.ErrorIs(t, err, domain.ErrInvalidStore)

	_, err = domain.ParseReceipt("")
	require.ErrorIs(t, err, domain.ErrInvalidReceipt)

	got, err := domain.ParseReceipt("ok:1")
	require.NoError(t, err)
	assert.Equal(t, "ok:1", got)
}

func TestCanPurchaseNFR8(t *testing.T) {
	t.Parallel()

	apt, err := domain.ParseApartmentID("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	require.NoError(t, err)

	require.NoError(t, domain.CanPurchase(nil, nil))

	require.NoError(t, domain.CanPurchase(
		[]domain.Occupancy{{ApartmentID: apt, Role: domain.RoleLandlord}},
		map[domain.ApartmentID][]domain.Member{apt: {{Role: domain.RoleLandlord}, {Role: domain.RoleTenant}}},
	))

	require.NoError(t, domain.CanPurchase(
		[]domain.Occupancy{{ApartmentID: apt, Role: domain.RoleTenant}},
		map[domain.ApartmentID][]domain.Member{apt: {{Role: domain.RoleTenant}}},
	))

	err = domain.CanPurchase(
		[]domain.Occupancy{{ApartmentID: apt, Role: domain.RoleTenant}},
		map[domain.ApartmentID][]domain.Member{apt: {{Role: domain.RoleLandlord}, {Role: domain.RoleTenant}}},
	)
	require.ErrorIs(t, err, domain.ErrTenantCannotPurchase)

	err = domain.CanPurchase(
		[]domain.Occupancy{{ApartmentID: apt, Role: domain.RoleTenant}},
		map[domain.ApartmentID][]domain.Member{apt: {{Role: domain.RoleResident}, {Role: domain.RoleTenant}}},
	)
	require.ErrorIs(t, err, domain.ErrTenantCannotPurchase)
}
