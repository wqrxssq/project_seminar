package premiumstub_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/adapters/premiumstub"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

func TestStubModes(t *testing.T) {
	t.Parallel()
	user := domain.UserID("bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb")

	deny := premiumstub.New(premiumstub.ModeDeny)
	ok, err := deny.HasPremium(t.Context(), user)
	require.NoError(t, err)
	assert.False(t, ok)

	allow := premiumstub.New(premiumstub.ModeAllow)
	ok, err = allow.HasPremium(t.Context(), user)
	require.NoError(t, err)
	assert.True(t, ok)

	users := premiumstub.New(premiumstub.ModeUsers)
	ok, err = users.HasPremium(t.Context(), user)
	require.NoError(t, err)
	assert.False(t, ok)
	users.Grant(user)
	ok, err = users.HasPremium(t.Context(), user)
	require.NoError(t, err)
	assert.True(t, ok)
}
