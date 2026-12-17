// Package pgtest starts a throwaway Postgres with a service's migrations
// applied. Only integration tests import it.
package pgtest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5" // registers pgx5://
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	pg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
)

// Image matches docker-compose.yml so tests see the same server version.
const Image = "postgres:16-alpine"

// New returns a pool to a fresh database with migrations/<service> applied.
// The container is removed when the test ends.
func New(t *testing.T, service string) *pgxpool.Pool {
	t.Helper()
	ctx := t.Context()

	ctr, err := postgres.Run(ctx, Image,
		postgres.WithDatabase(service),
		postgres.WithUsername(service),
		postgres.WithPassword(service+"-test"),
		postgres.BasicWaitStrategies(),
	)
	testcontainers.CleanupContainer(t, ctr)
	require.NoError(t, err)

	dsn, err := ctr.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)
	require.NoError(t, applyMigrations(service, dsn))

	pool, err := pg.Connect(ctx, dsn)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	return pool
}

func applyMigrations(service, dsn string) error {
	root, err := moduleRoot()
	if err != nil {
		return err
	}
	src, err := iofs.New(os.DirFS(filepath.Join(root, "migrations", service)), ".")
	if err != nil {
		return fmt.Errorf("open migrations dir: %w", err)
	}
	rest, ok := strings.CutPrefix(dsn, "postgres://")
	if !ok {
		return fmt.Errorf("unexpected dsn scheme: %q", dsn)
	}
	m, err := migrate.NewWithSourceInstance("iofs", src, "pgx5://"+rest)
	if err != nil {
		return fmt.Errorf("open migrations: %w", err)
	}
	defer func() { _, _ = m.Close() }()
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}

func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("getwd: %w", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("go.mod not found above test directory")
		}
		dir = parent
	}
}
