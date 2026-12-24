package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/domain"
)

func TestDefaultPreferencesAndPatch(t *testing.T) {
	t.Parallel()
	prefs := domain.DefaultPreferences()
	assert.True(t, prefs.Enabled(domain.TypeReadings))
	assert.True(t, prefs.Enabled(domain.TypePayments))
	assert.True(t, prefs.Enabled(domain.TypeMaintenance))
	assert.True(t, prefs.Enabled(domain.TypeDocumentDeadlines))

	off := false
	patched := prefs.Patch(nil, &off, nil, nil)
	assert.True(t, patched.Readings)
	assert.False(t, patched.Payments)
	assert.True(t, patched.Maintenance)
}

func TestLocalDayUsesDeviceZone(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 16, 22, 0, 0, 0, time.UTC)

	utc, err := domain.LocalDay(now, "")
	require.NoError(t, err)
	assert.Equal(t, domain.Date("2026-11-16"), utc)

	tokyo, err := domain.LocalDay(now, "Asia/Tokyo")
	require.NoError(t, err)
	assert.Equal(t, domain.Date("2026-11-17"), tokyo)
}

func TestCollapseIDJoinsUniqueKey(t *testing.T) {
	t.Parallel()
	got := domain.CollapseID("user", "task", "2026-11-16", domain.TypeDocumentDeadlines)
	assert.Equal(t, "user:task:2026-11-16:document_deadlines", got)
}
