package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
)

// ErrUserNotFound is returned when a bearer subject has no user row.
var ErrUserNotFound = errors.New("user not found")

// PutDevice stores the push token for one platform of the signed-in user.
type PutDevice struct {
	store LoginStore
	clock Clock
}

func NewPutDevice(store LoginStore, clock Clock) *PutDevice {
	return &PutDevice{store: store, clock: clock}
}

func (uc *PutDevice) Handle(ctx context.Context, rawUserID, rawPlatform, rawToken, rawTimezone string) error {
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return ErrUserNotFound
	}
	platform, err := domain.ParsePlatform(rawPlatform)
	if err != nil {
		return err
	}
	token, err := domain.ParsePushToken(rawToken)
	if err != nil {
		return err
	}
	timezone, err := domain.ParseTimezone(rawTimezone)
	if err != nil {
		return err
	}
	if _, err := uc.store.GetUserByID(ctx, userID); errors.Is(err, ErrNotFound) {
		return ErrUserNotFound
	} else if err != nil {
		return fmt.Errorf("load user: %w", err)
	}
	if timezone == "" {
		existing, getErr := uc.store.GetDevice(ctx, userID, platform)
		switch {
		case getErr == nil && existing.Timezone != "":
			timezone = existing.Timezone
		case getErr != nil && !errors.Is(getErr, ErrNotFound):
			return fmt.Errorf("load device: %w", getErr)
		default:
			timezone = domain.DefaultTimezone
		}
	}
	if err := uc.store.UpsertDevice(ctx, userID, platform, token, timezone, uc.clock.Now().UTC()); err != nil {
		return fmt.Errorf("upsert device: %w", err)
	}
	return nil
}
