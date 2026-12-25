package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/domain"
)

// UpdatePreferences patches omitted fields as unchanged.
type UpdatePreferences struct {
	store Store
	tx    TxManager
}

func NewUpdatePreferences(store Store, tx TxManager) *UpdatePreferences {
	return &UpdatePreferences{store: store, tx: tx}
}

func (uc *UpdatePreferences) Handle(
	ctx context.Context,
	rawUserID string,
	readings, payments, maintenance, documents *bool,
) (domain.Preferences, error) {
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return domain.Preferences{}, err
	}
	var saved domain.Preferences
	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		current, loadErr := uc.store.GetPreferences(ctx, userID)
		if errors.Is(loadErr, ErrNotFound) {
			current = domain.DefaultPreferences()
		} else if loadErr != nil {
			return fmt.Errorf("load preferences: %w", loadErr)
		}
		next := current.Patch(readings, payments, maintenance, documents)
		saved, loadErr = uc.store.UpsertPreferences(ctx, userID, next)
		if loadErr != nil {
			return fmt.Errorf("save preferences: %w", loadErr)
		}
		return nil
	})
	if err != nil {
		return domain.Preferences{}, err
	}
	return saved, nil
}
