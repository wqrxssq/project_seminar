package pushfake_test

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/adapters/pushfake"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/domain"
)

func TestFakeLogsDispatchWithoutToken(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	err := pushfake.New(logger).Send(t.Context(), app.Push{
		UserID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", TaskID: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
		Type: domain.TypeReadings, CollapseID: "collapse", Platform: "ios", Token: "secret-token",
	})
	require.NoError(t, err)
	assert.Contains(t, buf.String(), "dev push dispatched")
	assert.NotContains(t, buf.String(), "secret-token")
}
