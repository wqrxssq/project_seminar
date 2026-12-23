package storefake_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/adapters/storefake"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
)

func TestFakeAcceptsPrefixedReceipt(t *testing.T) {
	t.Parallel()
	fake := storefake.New()

	ok, err := fake.Verify(t.Context(), domain.StoreAppStore, "ok:abc")
	require.NoError(t, err)
	assert.True(t, ok)

	ok, err = fake.Verify(t.Context(), domain.StoreGooglePlay, "refuse:abc")
	require.NoError(t, err)
	assert.False(t, ok)
}
