package fcm_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/adapters/fcm"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/app"
)

func TestSendWithoutCredentialsDoesNotNeedNetwork(t *testing.T) {
	t.Parallel()
	client, err := fcm.New(t.Context(), fcm.Config{})
	require.NoError(t, err)
	err = client.Send(t.Context(), app.Push{Token: "device", CollapseID: "c"})
	require.Error(t, err)
}
