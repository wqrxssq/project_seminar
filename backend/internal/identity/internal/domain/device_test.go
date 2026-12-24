package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
)

func TestParseTimezoneAcceptsIANAAndEmpty(t *testing.T) {
	t.Parallel()

	empty, err := domain.ParseTimezone("")
	require.NoError(t, err)
	assert.Empty(t, empty)

	got, err := domain.ParseTimezone("Europe/Moscow")
	require.NoError(t, err)
	assert.Equal(t, "Europe/Moscow", got)

	_, err = domain.ParseTimezone("Not/AZone")
	require.ErrorIs(t, err, domain.ErrInvalidTimezone)
}
