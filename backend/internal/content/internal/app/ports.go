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
