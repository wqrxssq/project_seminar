package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

const (
	apartmentID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	userID      = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
)

func TestParseRoleAndSide(t *testing.T) {
	t.Parallel()
	tests := []struct {
		role string
		side domain.Side
	}{
		{"landlord", domain.SideLandlord},
		{"resident", domain.SideLandlord},
		{"tenant", domain.SideTenant},
	}
	for _, tt := range tests {
		t.Run(tt.role, func(t *testing.T) {
			t.Parallel()
			role, err := domain.ParseRole(tt.role)
			require.NoError(t, err)
			side, err := domain.SideForRole(role)
			require.NoError(t, err)
			assert.Equal(t, tt.side, side)
		})
	}

	_, err := domain.ParseRole("owner")
	require.ErrorIs(t, err, domain.ErrInvalidRole)
}

func TestNewOwner(t *testing.T) {
	t.Parallel()
	apt, err := domain.ParseApartmentID(apartmentID)
	require.NoError(t, err)
	user, err := domain.ParseUserID(userID)
	require.NoError(t, err)

	got, err := domain.NewOwner(apt, user, domain.RoleResident)
	require.NoError(t, err)
	assert.Equal(t, domain.Membership{
		ApartmentID: apt,
		UserID:      user,
		Role:        domain.RoleResident,
		Side:        domain.SideLandlord,
		Owner:       true,
	}, got)
	assert.True(t, got.SameClaim(domain.RoleResident))
	assert.False(t, got.SameClaim(domain.RoleLandlord))
}

func TestCheckLimit(t *testing.T) {
	t.Parallel()
	require.NoError(t, domain.CheckLimit(0, 1))
	require.ErrorIs(t, domain.CheckLimit(1, 1), domain.ErrApartmentLimit)
	require.ErrorIs(t, domain.CheckLimit(0, 0), domain.ErrInvalidLimit)
}

func TestParseIDs(t *testing.T) {
	t.Parallel()
	_, err := domain.ParseUserID("nope")
	require.ErrorIs(t, err, domain.ErrInvalidUserID)
	_, err = domain.ParseApartmentID("nope")
	require.ErrorIs(t, err, domain.ErrInvalidApartmentID)
}

func TestNewMemberIsNotOwner(t *testing.T) {
	t.Parallel()
	apt, err := domain.ParseApartmentID(apartmentID)
	require.NoError(t, err)
	user, err := domain.ParseUserID(userID)
	require.NoError(t, err)

	got, err := domain.NewMember(apt, user, domain.RoleTenant)
	require.NoError(t, err)
	assert.False(t, got.Owner)
	assert.Equal(t, domain.SideTenant, got.Side)
}

func TestCloseTenantSideError(t *testing.T) {
	t.Parallel()
	apt, err := domain.ParseApartmentID(apartmentID)
	require.NoError(t, err)
	user, err := domain.ParseUserID(userID)
	require.NoError(t, err)

	landlord, err := domain.NewOwner(apt, user, domain.RoleLandlord)
	require.NoError(t, err)
	require.NoError(t, landlord.CloseTenantSideError())

	resident, err := domain.NewOwner(apt, user, domain.RoleResident)
	require.NoError(t, err)
	require.NoError(t, resident.CloseTenantSideError())

	coLandlord, err := domain.NewMember(apt, user, domain.RoleLandlord)
	require.NoError(t, err)
	require.ErrorIs(t, coLandlord.CloseTenantSideError(), domain.ErrNotOwner)

	tenant, err := domain.NewOwner(apt, user, domain.RoleTenant)
	require.NoError(t, err)
	require.ErrorIs(t, tenant.CloseTenantSideError(), domain.ErrWrongSide)
}

func TestBecomeLandlord(t *testing.T) {
	t.Parallel()
	apt, err := domain.ParseApartmentID(apartmentID)
	require.NoError(t, err)
	user, err := domain.ParseUserID(userID)
	require.NoError(t, err)
	resident, err := domain.NewOwner(apt, user, domain.RoleResident)
	require.NoError(t, err)

	got, err := resident.BecomeLandlord()
	require.NoError(t, err)
	assert.Equal(t, domain.RoleLandlord, got.Role)
	assert.Equal(t, domain.SideLandlord, got.Side)
	assert.True(t, got.Owner)
}
