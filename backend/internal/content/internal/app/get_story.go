package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/domain"
)

// GetStory opens one card by its raw id from the request.
type GetStory struct {
	repo StoryRepository
}

func NewGetStory(repo StoryRepository) *GetStory {
	return &GetStory{repo: repo}
}

func (uc *GetStory) Handle(ctx context.Context, rawID string) (domain.Story, error) {
	id, err := domain.ParseStoryID(rawID)
	if err != nil {
		return domain.Story{}, err
	}
	story, err := uc.repo.GetStory(ctx, id)
	if err != nil {
		return domain.Story{}, fmt.Errorf("load story %q: %w", id, err)
	}
	return story, nil
}
