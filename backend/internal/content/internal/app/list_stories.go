package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/domain"
)

// ListStories returns the deck in display order.
type ListStories struct {
	repo StoryRepository
}

func NewListStories(repo StoryRepository) *ListStories {
	return &ListStories{repo: repo}
}

func (uc *ListStories) Handle(ctx context.Context) ([]domain.Story, error) {
	rows, err := uc.repo.ListStories(ctx)
	if err != nil {
		return nil, fmt.Errorf("load stories: %w", err)
	}
	// The database CHECKs guard the same rule, but a partial seed would
	// otherwise reach the phone as a three-card deck.
	deck, err := domain.NewDeck(rows)
	if err != nil {
		return nil, fmt.Errorf("build deck: %w", err)
	}
	return deck.Stories(), nil
}
