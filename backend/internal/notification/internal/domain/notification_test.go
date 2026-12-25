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

func TestCollapseIDFitsAPNsAndStaysStable(t *testing.T) {
	t.Parallel()
	user := domain.UserID("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	task := domain.TaskID("bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb")
	day := domain.Date("2026-12-31")

	for _, kind := range []domain.Type{
		domain.TypeReadings, domain.TypePayments, domain.TypeMaintenance, domain.TypeDocumentDeadlines,
	} {
		raw := string(user) + ":" + string(task) + ":" + string(day) + ":" + string(kind)
		require.Greater(t, len(raw), 64)

		got := domain.CollapseID(user, task, day, kind)
		assert.LessOrEqual(t, len(got), 64)
		assert.Equal(t, got, domain.CollapseID(user, task, day, kind))
		assert.NotEqual(t, raw, got)
	}

	assert.NotEqual(t,
		domain.CollapseID(user, task, day, domain.TypeReadings),
		domain.CollapseID(user, task, day, domain.TypePayments),
	)
}
