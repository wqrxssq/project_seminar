package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/domain"
)

// ListTasks returns the month projection after membership.Authorize.
type ListTasks struct {
	store      Store
	membership Membership
	apartments Apartments
	ids        IDGenerator
	clock      Clock
	tx         TxManager
}

func NewListTasks(store Store, membership Membership, apartments Apartments, ids IDGenerator, clock Clock, tx TxManager) *ListTasks {
	return &ListTasks{store: store, membership: membership, apartments: apartments, ids: ids, clock: clock, tx: tx}
}

func (uc *ListTasks) Handle(ctx context.Context, rawUserID, rawApartmentID, rawMonth string) ([]domain.Task, error) {
	apartmentID, err := authorize(ctx, uc.membership, uc.apartments, rawUserID, rawApartmentID)
	if err != nil {
		return nil, err
	}
	month := domain.MonthOf(uc.clock.Today())
	if rawMonth != "" {
		month, err = domain.ParseMonth(rawMonth)
		if err != nil {
			return nil, err
		}
	}
	var tasks []domain.Task
	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := ensureMonth(ctx, uc.store, uc.ids, apartmentID, month); err != nil {
			return err
		}
		rows, err := uc.store.ListMonthTasks(ctx, apartmentID, month)
		if err != nil {
			return fmt.Errorf("list tasks: %w", err)
		}
		tasks = rows
		return nil
	})
	if err != nil {
		return nil, err
	}
	return tasks, nil
}
