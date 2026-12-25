package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
)

// ListUserDevices returns stored devices so notification can send at push time.
type ListUserDevices struct {
	store LoginStore
}

func NewListUserDevices(store LoginStore) *ListUserDevices {
	return &ListUserDevices{store: store}
}

func (uc *ListUserDevices) Handle(ctx context.Context, rawUserID string) ([]DeviceRecord, error) {
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return nil, err
	}
	rows, err := uc.store.ListUserDevices(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}
	return rows, nil
}
