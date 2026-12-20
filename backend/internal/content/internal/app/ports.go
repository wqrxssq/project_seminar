// Package app holds the content use cases and the ports they need.
package app

import (
	"context"

	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/domain"
)

// StoryRepository is implemented by adapters/postgres.
type StoryRepository interface {
	ListStories(ctx context.Context) ([]domain.Story, error)
	// GetStory returns domain.ErrStoryNotFound when the row is missing.
	GetStory(ctx context.Context, id domain.StoryID) (domain.Story, error)
}

// TxManager runs fn in one database transaction. Nested calls join the outer tx.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(context.Context) error) error
}

// DeckAnnouncer records that the FR-20 deck is ready and writes the outbox row.
// A second call is a no-op.
type DeckAnnouncer interface {
	AnnounceReady(ctx context.Context, storyIDs []domain.StoryID) error
}
