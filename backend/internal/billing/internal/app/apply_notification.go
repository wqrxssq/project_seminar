package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
)

// ApplyStoreNotification renews or revokes Premium from a store event.
type ApplyStoreNotification struct {
	store  Store
	tx     TxManager
	parser NotificationParser
	clock  Clock
}

func NewApplyStoreNotification(store Store, tx TxManager, parser NotificationParser, clock Clock) *ApplyStoreNotification {
	return &ApplyStoreNotification{store: store, tx: tx, parser: parser, clock: clock}
}

func (uc *ApplyStoreNotification) Handle(ctx context.Context, rawStore string, payload []byte, auth NotifyAuth) error {
	store, err := domain.ParseStore(rawStore)
	if err != nil {
		return err
	}
	note, err := uc.parser.Parse(ctx, store, payload, auth)
	if err != nil {
		return err
	}
	if note.Action == domain.NotifyIgnore {
		return nil
	}
	if note.ID == "" {
		return domain.ErrInvalidNotification
	}

	return uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.store.RememberNotification(ctx, store, note.ID); err != nil {
			if errors.Is(err, ErrNotificationSeen) {
				return nil
			}
			return err
		}
		if note.Receipt == "" {
			return nil
		}
		userID, err := uc.store.UserByReceipt(ctx, store, note.Receipt)
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("lookup receipt: %w", err)
		}
		switch note.Action {
		case domain.NotifyRenew:
			return uc.renew(ctx, userID)
		case domain.NotifyRevoke:
			return uc.store.RevokePremium(ctx, userID)
		default:
			return nil
		}
	})
}

func (uc *ApplyStoreNotification) renew(ctx context.Context, userID domain.UserID) error {
	now := uc.clock.Now()
	current, err := uc.store.GetRecord(ctx, userID)
	expires := domain.NextExpiry(now)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return fmt.Errorf("load entitlement: %w", err)
	}
	if err == nil {
		expires = domain.RenewFrom(now, current.ExpiresAt)
	}
	if err := uc.store.SetPremiumUntil(ctx, userID, expires); err != nil {
		return fmt.Errorf("renew premium: %w", err)
	}
	return nil
}
