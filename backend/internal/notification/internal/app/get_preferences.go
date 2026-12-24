package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/domain"
)

// GetPreferences returns the four switches. A missing row is all-on.
type GetPreferences struct {
	store Store
}

func NewGetPreferences(store Store) *GetPreferences {
	return &GetPreferences{store: store}
}

func (uc *GetPreferences) Handle(ctx context.Context, rawUserID string) (domain.Preferences, error) {
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return domain.Preferences{}, err
	}
	got, err := uc.store.GetPreferences(ctx, userID)
	if errors.Is(err, ErrNotFound) {
		return domain.DefaultPreferences(), nil
	}
	if err != nil {
		return domain.Preferences{}, fmt.Errorf("load preferences: %w", err)
	}
	return got, nil
}
