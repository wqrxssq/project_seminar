package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

const activateAttempts = 3

// finishActive retries Activate so a claimed owner is not left on a provisioning row.
func finishActive(ctx context.Context, store Store, apt domain.Apartment) (domain.Apartment, error) {
	if apt.Status == domain.StatusActive {
		return apt, nil
	}
	var err error
	for range activateAttempts {
		err = store.Activate(ctx, apt.ID)
		if err == nil {
			active, actErr := apt.Activate()
			if actErr != nil {
				return domain.Apartment{}, actErr
			}
			return active, nil
		}
	}
	return domain.Apartment{}, fmt.Errorf("activate apartment: %w", err)
}
