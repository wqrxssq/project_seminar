//go:build integration

package postgres_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/domain"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/pgtest"
)

func TestDeliveryUniqueKeyAndDefaultPreferences(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "notification")
	repo := postgres.NewRepository(pool)
	userID := domain.UserID("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")

	_, err := repo.GetPreferences(t.Context(), userID)
	require.ErrorIs(t, err, app.ErrNotFound)

	saved, err := repo.UpsertPreferences(t.Context(), userID, domain.DefaultPreferences())
	require.NoError(t, err)
	assert.True(t, saved.Readings)

	delivery := domain.Delivery{
		UserID: userID, TaskID: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
		LocalDueDay: "2026-12-31", Type: domain.TypePayments, CollapseID: "collapse-1",
	}
	inserted, err := repo.InsertDelivery(t.Context(), delivery)
	require.NoError(t, err)
	assert.True(t, inserted)
	again, err := repo.InsertDelivery(t.Context(), delivery)
	require.NoError(t, err)
	assert.False(t, again)
}
