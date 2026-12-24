package app_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/domain"
)

const (
	userA  = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	userB  = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	taskID = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
)

func TestNewUserHasAllTypesOnAndPatchKeepsOmitted(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	got, err := app.NewGetPreferences(store).Handle(t.Context(), userA)
	require.NoError(t, err)
	assert.Equal(t, domain.DefaultPreferences(), got)

	off := false
	patched, err := app.NewUpdatePreferences(store, passthroughTx{}).Handle(t.Context(), userA, nil, &off, nil, nil)
	require.NoError(t, err)
	assert.True(t, patched.Readings)
	assert.False(t, patched.Payments)
	assert.True(t, patched.Maintenance)
	assert.True(t, patched.DocumentDeadlines)
}

func TestDeliverSkipsDisabledTypeAndRepeats(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	off := false
	_, err := app.NewUpdatePreferences(store, passthroughTx{}).Handle(t.Context(), userA, nil, &off, nil, nil)
	require.NoError(t, err)

	devices := stubDevices{rows: map[domain.UserID][]domain.Device{
		userA: {{Platform: "ios", PushToken: "token-a", Timezone: "UTC"}},
		userB: {{Platform: "android", PushToken: "token-b", Timezone: "UTC"}},
	}}
	sender := &recordingSender{}
	deliver := app.NewDeliverTaskDue(store, devices, sender, frozenClock{now: time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)}, passthroughTx{})
	due := app.TaskDue{TaskID: taskID, Type: "payments", DueOn: "2026-12-31", RecipientIDs: []string{userA, userB}}
	require.NoError(t, deliver.Handle(t.Context(), due))
	require.Len(t, sender.sent, 1)
	assert.Equal(t, domain.UserID(userB), sender.sent[0].UserID)
	assert.NotContains(t, sender.sent[0].CollapseID, "token")

	require.NoError(t, deliver.Handle(t.Context(), due))
	assert.Len(t, sender.sent, 1)

	nextDay := app.NewDeliverTaskDue(store, devices, sender, frozenClock{now: time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)}, passthroughTx{})
	require.NoError(t, nextDay.Handle(t.Context(), due))
	assert.Len(t, sender.sent, 1)
}

func TestDeliverWaitsForLocalDueDay(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	devices := stubDevices{rows: map[domain.UserID][]domain.Device{
		userA: {{Platform: "ios", PushToken: "token-a", Timezone: "Pacific/Honolulu"}},
	}}
	sender := &recordingSender{}
	// 2026-12-31 08:00 UTC is still 2026-12-30 in Honolulu.
	early := app.NewDeliverTaskDue(store, devices, sender, frozenClock{now: time.Date(2026, 12, 31, 8, 0, 0, 0, time.UTC)}, passthroughTx{})
	due := app.TaskDue{TaskID: taskID, Type: "readings", DueOn: "2026-12-31", RecipientIDs: []string{userA}}
	require.NoError(t, early.Handle(t.Context(), due))
	assert.Empty(t, sender.sent)

	onDay := app.NewDeliverTaskDue(store, devices, sender, frozenClock{now: time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)}, passthroughTx{})
	require.NoError(t, onDay.Handle(t.Context(), due))
	require.Len(t, sender.sent, 1)
}
