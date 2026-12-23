package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

func TestInvitedRole(t *testing.T) {
	t.Parallel()
	tests := []struct {
		kind    domain.InviteKind
		inviter domain.Role
		want    domain.Role
	}{
		{domain.InviteCounterparty, domain.RoleLandlord, domain.RoleTenant},
		{domain.InviteCounterparty, domain.RoleResident, domain.RoleTenant},
		{domain.InviteCounterparty, domain.RoleTenant, domain.RoleLandlord},
		{domain.InviteSameSide, domain.RoleResident, domain.RoleResident},
		{domain.InviteSameSide, domain.RoleLandlord, domain.RoleLandlord},
	}
	for _, tt := range tests {
		t.Run(string(tt.kind)+"_"+string(tt.inviter), func(t *testing.T) {
			t.Parallel()
			got, err := domain.InvitedRole(tt.kind, tt.inviter)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}

	_, err := domain.ParseInviteKind("other")
	require.ErrorIs(t, err, domain.ErrInvalidInviteKind)
	_, err = domain.ParseInviteCode("")
	require.ErrorIs(t, err, domain.ErrInvalidInviteCode)
}

func TestNewInviteExpiresAfterSevenDays(t *testing.T) {
	t.Parallel()
	apt, err := domain.ParseApartmentID(apartmentID)
	require.NoError(t, err)
	user, err := domain.ParseUserID(userID)
	require.NoError(t, err)
	created := time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)

	got, err := domain.NewInvite("code-1", apt, user, domain.InviteCounterparty, domain.RoleResident, created)
	require.NoError(t, err)
	assert.Equal(t, domain.RoleTenant, got.InvitedRole)
	assert.Equal(t, domain.SideTenant, got.InvitedSide)
	assert.Equal(t, created.Add(domain.InviteTTL), got.ExpiresAt)
	assert.False(t, got.Expired(created.Add(domain.InviteTTL-time.Second)))
	assert.True(t, got.Expired(created.Add(domain.InviteTTL)))
	assert.True(t, got.Expired(created.Add(domain.InviteTTL+time.Hour)))
}
