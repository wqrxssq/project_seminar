package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/domain"
)

// EventDeckReady is the platform example event: the seeded deck is valid.
const EventDeckReady = "content.deck.ready"

// AnnounceDeck checks the FR-20 deck and records content.deck.ready once.
type AnnounceDeck struct {
	repo      StoryRepository
	tx        TxManager
	announcer DeckAnnouncer
}

// NewAnnounceDeck returns the startup use case for the example event.
func NewAnnounceDeck(repo StoryRepository, tx TxManager, announcer DeckAnnouncer) *AnnounceDeck {
	return &AnnounceDeck{repo: repo, tx: tx, announcer: announcer}
}

// Handle loads the deck and writes the announcement in one transaction.
func (uc *AnnounceDeck) Handle(ctx context.Context) error {
	return uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		rows, err := uc.repo.ListStories(ctx)
		if err != nil {
			return fmt.Errorf("load stories: %w", err)
		}
		deck, err := domain.NewDeck(rows)
		if err != nil {
			return fmt.Errorf("build deck: %w", err)
		}
		ids := make([]domain.StoryID, 0, len(deck.Stories()))
		for _, s := range deck.Stories() {
			ids = append(ids, s.ID)
		}
		if err := uc.announcer.AnnounceReady(ctx, ids); err != nil {
			return fmt.Errorf("announce deck: %w", err)
		}
		return nil
	})
}
