package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/domain"
)

// CreateMaintenanceTask stores a dated maintenance item for both sides.
type CreateMaintenanceTask struct {
	store      Store
	membership Membership
	apartments Apartments
	ids        IDGenerator
	tx         TxManager
}

func NewCreateMaintenanceTask(store Store, membership Membership, apartments Apartments, ids IDGenerator, tx TxManager) *CreateMaintenanceTask {
	return &CreateMaintenanceTask{store: store, membership: membership, apartments: apartments, ids: ids, tx: tx}
}

func (uc *CreateMaintenanceTask) Handle(ctx context.Context, rawUserID, rawApartmentID, rawTitle, rawDue string) (domain.Task, error) {
	apartmentID, err := authorize(ctx, uc.membership, uc.apartments, rawUserID, rawApartmentID)
	if err != nil {
		return domain.Task{}, err
	}
	title, err := domain.ParseTitle(rawTitle)
	if err != nil {
		return domain.Task{}, err
	}
	due, err := domain.ParseDate(rawDue)
	if err != nil {
		return domain.Task{}, err
	}
	task := domain.Task{
		ID: uc.ids.NewTaskID(), ApartmentID: apartmentID, Kind: domain.KindMaintenance,
		Status: domain.StatusOpen, Month: domain.MonthOf(due), DueOn: due, Title: title,
	}
	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.store.UpsertApartment(ctx, apartmentID); err != nil {
			return fmt.Errorf("remember apartment: %w", err)
		}
		if err := uc.store.InsertTask(ctx, task); err != nil {
			return fmt.Errorf("insert maintenance: %w", err)
		}
		return nil
	})
	if err != nil {
		return domain.Task{}, err
	}
	return task, nil
}
