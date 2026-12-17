// Package postgres implements app.StoryRepository on the content database.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/adapters/postgres/sqlcgen"
	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/domain"
)

var _ app.StoryRepository = (*Repository)(nil)

type Repository struct {
	q *sqlcgen.Queries
}

func NewRepository(db sqlcgen.DBTX) *Repository {
	return &Repository{q: sqlcgen.New(db)}
}

func (r *Repository) ListStories(ctx context.Context) ([]domain.Story, error) {
	rows, err := r.q.ListStories(ctx)
	if err != nil {
		return nil, fmt.Errorf("list stories: %w", err)
	}
	out := make([]domain.Story, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.Story{ID: domain.StoryID(row.ID), Title: row.Title, Body: row.Body})
	}
	return out, nil
}

func (r *Repository) GetStory(ctx context.Context, id domain.StoryID) (domain.Story, error) {
	row, err := r.q.GetStory(ctx, string(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Story{}, domain.ErrStoryNotFound
	}
	if err != nil {
		return domain.Story{}, fmt.Errorf("get story: %w", err)
	}
	return domain.Story{ID: domain.StoryID(row.ID), Title: row.Title, Body: row.Body}, nil
}
