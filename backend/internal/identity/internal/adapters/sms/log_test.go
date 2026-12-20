package sms_test

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/adapters/sms"
)

func TestLogSenderWritesDevMessage(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	sender := sms.NewLogSender(logger)

	require.NoError(t, sender.Send(t.Context(), "+79991234567", "123456"))
	assert.Contains(t, buf.String(), `"msg":"dev sms dispatched"`)
	assert.Contains(t, buf.String(), `"code":"123456"`)
	assert.Contains(t, buf.String(), `"phone":"+79991234567"`)
}
