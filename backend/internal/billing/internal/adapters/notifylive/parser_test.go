package notifylive_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/adapters/notifylive"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
)

func TestLiveParserWithoutCredentialsIsUnavailable(t *testing.T) {
	t.Parallel()
	parser := notifylive.New(notifylive.Config{})
	_, err := parser.Parse(t.Context(), domain.StoreAppStore, []byte(`{"signedPayload":"x"}`), app.NotifyAuth{})
	require.ErrorIs(t, err, domain.ErrStoreUnavailable)
}

func TestLiveParserDoesNotAcceptUnsignedPayload(t *testing.T) {
	t.Parallel()
	parser := notifylive.New(notifylive.Config{AppStoreToken: "token"})
	_, err := parser.Parse(t.Context(), domain.StoreAppStore, []byte(`{"signedPayload":"x"}`), app.NotifyAuth{Secret: "draft"})
	require.ErrorIs(t, err, domain.ErrStoreUnavailable)
}
