//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/domain"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/pgtest"
)

func TestObjectCommitAndReject(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "media")
	repo := postgres.NewRepository(pool)
	obj, err := domain.NewReserved(
		"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
		domain.PurposeReadingPhoto(),
		"image/png",
		8,
	)
	require.NoError(t, err)
	require.NoError(t, repo.Insert(t.Context(), obj))

	got, err := repo.Get(t.Context(), obj.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusReserved(), got.Status)

	require.NoError(t, repo.MarkCommitted(t.Context(), obj.ID, domain.CommittedKey(obj.ID), 8, "abc"))
	got, err = repo.Get(t.Context(), obj.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusCommitted(), got.Status)
	assert.Equal(t, domain.CommittedKey(obj.ID), got.Key)
	assert.Equal(t, "abc", got.SHA256)
	require.ErrorIs(t, repo.MarkCommitted(t.Context(), obj.ID, domain.CommittedKey(obj.ID), 8, "abc"), app.ErrNotFound)

	_, err = repo.Get(t.Context(), "cccccccc-cccc-4ccc-8ccc-cccccccccccc")
	require.ErrorIs(t, err, app.ErrNotFound)
}

func TestObjectTypeAndSizeAreEnforcedBySchema(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "media")

	_, err := pool.Exec(t.Context(), `
		INSERT INTO objects (id, apartment_id, purpose, object_key, content_type, declared_size, status)
		VALUES ($1, $2, 'reading_photo', 'objects/pdf', 'application/pdf', 8, 'reserved')`,
		"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
	)
	require.Error(t, err)
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	assert.Equal(t, "23514", pgErr.Code)

	_, err = pool.Exec(t.Context(), `
		INSERT INTO objects (id, apartment_id, purpose, object_key, content_type, declared_size, status)
		VALUES ($1, $2, 'reading_photo', 'objects/big', 'image/jpeg', 20971521, 'reserved')`,
		"cccccccc-cccc-4ccc-8ccc-cccccccccccc",
		"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
	)
	require.Error(t, err)
	require.ErrorAs(t, err, &pgErr)
	assert.Equal(t, "23514", pgErr.Code)
}
