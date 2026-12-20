// Package postgres implements app.StoryRepository on the content database.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/adapters/postgres/sqlcgen"
	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/domain"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/outbox"
	platformpg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
)

var (
	_ app.StoryRepository = (*Repository)(nil)
	_ app.DeckAnnouncer   = (*Announcer)(nil)
)

const deckReadyMetaKey = "deck_ready_event_id"

type Repository struct {
	db sqlcgen.DBTX
}

func NewRepository(db sqlcgen.DBTX) *Repository {
	return &Repository{db: db}
}

func (r *Repository) queries(ctx context.Context) *sqlcgen.Queries {
	return sqlcgen.New(platformpg.DB(ctx, r.db))
}

func (r *Repository) ListStories(ctx context.Context) ([]domain.Story, error) {
	rows, err := r.queries(ctx).ListStories(ctx)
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
	row, err := r.queries(ctx).GetStory(ctx, string(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Story{}, domain.ErrStoryNotFound
	}
	if err != nil {
		return domain.Story{}, fmt.Errorf("get story: %w", err)
	}
	return domain.Story{ID: domain.StoryID(row.ID), Title: row.Title, Body: row.Body}, nil
}

// Announcer claims the one-shot deck event and appends it to the outbox.
type Announcer struct {
	db     sqlcgen.DBTX
	outbox *outbox.Store
}

// NewAnnouncer returns a DeckAnnouncer bound to db and the outbox store.
func NewAnnouncer(db sqlcgen.DBTX, store *outbox.Store) *Announcer {
	return &Announcer{db: db, outbox: store}
}

// AnnounceReady writes app_meta and the outbox row on the current transaction.
func (a *Announcer) AnnounceReady(ctx context.Context, storyIDs []domain.StoryID) error {
	db := platformpg.DB(ctx, a.db)
	eventID := uuid.New()
	tag, err := db.Exec(ctx, `
		INSERT INTO app_meta (key, value)
		VALUES ($1, $2)
		ON CONFLICT (key) DO NOTHING`,
		deckReadyMetaKey, eventID.String())
	if err != nil {
		return fmt.Errorf("claim deck ready: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil
	}

	ids := make([]string, 0, len(storyIDs))
	for _, id := range storyIDs {
		ids = append(ids, string(id))
	}
	payload, err := json.Marshal(map[string][]string{"story_ids": ids})
	if err != nil {
		return fmt.Errorf("encode deck payload: %w", err)
	}
	return a.outbox.Append(ctx, outbox.Event{
		ID:      eventID,
		Type:    app.EventDeckReady,
		Payload: payload,
	})
}
