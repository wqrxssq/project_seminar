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
