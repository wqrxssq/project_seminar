package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/domain"
)

// CompleteMaintenanceTask closes an open maintenance item and records
// maintenance.completed. Other kinds stay on their own facts.
type CompleteMaintenanceTask struct {
	store      Store
	membership Membership
	apartments Apartments
	events     Events
	tx         TxManager
}

func NewCompleteMaintenanceTask(store Store, membership Membership, apartments Apartments, events Events, tx TxManager) *CompleteMaintenanceTask {
	return &CompleteMaintenanceTask{store: store, membership: membership, apartments: apartments, events: events, tx: tx}
}

func (uc *CompleteMaintenanceTask) Handle(ctx context.Context, rawUserID, rawApartmentID, rawTaskID string) (domain.Task, error) {
	apartmentID, err := authorize(ctx, uc.membership, uc.apartments, rawUserID, rawApartmentID)
	if err != nil {
		return domain.Task{}, err
	}
	taskID, err := domain.ParseTaskID(rawTaskID)
	if err != nil {
		return domain.Task{}, err
	}
	var closed domain.Task
	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		task, err := uc.store.GetTask(ctx, taskID)
		if errors.Is(err, ErrNotFound) {
			return domain.ErrTaskNotFound
		}
		if err != nil {
			return fmt.Errorf("load task: %w", err)
		}
		if task.ApartmentID != apartmentID {
			return domain.ErrTaskNotFound
		}
		if task.Kind != domain.KindMaintenance {
			return domain.ErrNotMaintenance
		}
		if task.Status == domain.StatusClosed {
			return domain.ErrTaskClosed
		}
		if err := uc.store.CloseTask(ctx, task.ID); err != nil {
			return fmt.Errorf("close maintenance: %w", err)
		}
		if err := uc.events.MaintenanceCompleted(ctx, MaintenanceCompleted{
			TaskID: task.ID, ApartmentID: task.ApartmentID, Title: task.Title,
		}); err != nil {
			return fmt.Errorf("maintenance completed: %w", err)
		}
		task.Status = domain.StatusClosed
		closed = task
		return nil
	})
	if err != nil {
		return domain.Task{}, err
	}
	return closed, nil
}
