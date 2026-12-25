package identity

import (
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/adapters/sms"
)

func TestSMSSenderLog(t *testing.T) {
	t.Parallel()
	sender, err := smsSender(Config{SMSAdapter: "log"}, slog.New(slog.DiscardHandler))
	require.NoError(t, err)
	_, ok := sender.(*sms.LogSender)
	assert.True(t, ok)
}

func TestSMSSenderLiveRequiresAPIID(t *testing.T) {
	t.Parallel()
	sender, err := smsSender(Config{SMSAdapter: "live"}, slog.New(slog.DiscardHandler))
	require.Error(t, err)
	assert.Nil(t, sender)
	assert.Contains(t, err.Error(), "SMSRU_API_ID")
}

func TestSMSSenderLiveWithAPIID(t *testing.T) {
	t.Parallel()
	sender, err := smsSender(Config{SMSAdapter: "live", SMSRUAPIID: "test-api-id"}, slog.New(slog.DiscardHandler))
	require.NoError(t, err)
	_, ok := sender.(*sms.LiveSender)
	assert.True(t, ok)
}

func TestSMSSenderUnknownAdapter(t *testing.T) {
	t.Parallel()
	_, err := smsSender(Config{SMSAdapter: "twilio"}, slog.New(slog.DiscardHandler))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported SMS_ADAPTER")
}
