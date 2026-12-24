package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/domain"
)

func ensureMonth(ctx context.Context, store Store, ids IDGenerator, apartmentID domain.ApartmentID, month domain.Month) error {
	if err := store.UpsertApartment(ctx, apartmentID); err != nil {
		return fmt.Errorf("remember apartment: %w", err)
	}
	due, err := domain.LastDay(month)
	if err != nil {
		return err
	}
	settled, err := store.HasSettledPayment(ctx, apartmentID, month)
	if err != nil {
		return fmt.Errorf("payment settled: %w", err)
	}
	if err := ensurePaymentTask(ctx, store, ids, apartmentID, month, due, settled); err != nil {
		return err
	}
	meters, err := store.ListMeters(ctx, apartmentID)
	if err != nil {
		return fmt.Errorf("list meters: %w", err)
	}
	for _, meterID := range meters {
		if err := ensureReadingTask(ctx, store, ids, apartmentID, meterID, month, due); err != nil {
			return err
		}
	}
	return nil
}

func ensurePaymentTask(
	ctx context.Context,
	store Store,
	ids IDGenerator,
	apartmentID domain.ApartmentID,
	month domain.Month,
	due domain.Date,
	settled bool,
) error {
	task, err := store.GetPaymentTask(ctx, apartmentID, month)
	if errors.Is(err, ErrNotFound) {
		status := domain.StatusOpen
		if settled {
			status = domain.StatusClosed
		}
		return store.InsertTask(ctx, domain.Task{
			ID: ids.NewTaskID(), ApartmentID: apartmentID, Kind: domain.KindPayment,
			Status: status, Month: month, DueOn: due,
		})
	}
	if err != nil {
		return fmt.Errorf("load payment task: %w", err)
	}
	if settled && task.Status == domain.StatusOpen {
		return store.CloseTask(ctx, task.ID)
	}
	return nil
}

func ensureReadingTask(
	ctx context.Context,
	store Store,
	ids IDGenerator,
	apartmentID domain.ApartmentID,
	meterID domain.MeterID,
	month domain.Month,
	due domain.Date,
) error {
	committed, err := store.HasCommittedReading(ctx, meterID, month)
	if err != nil {
		return fmt.Errorf("committed reading: %w", err)
	}
	task, err := store.GetReadingTask(ctx, apartmentID, meterID, month)
	if errors.Is(err, ErrNotFound) {
		status := domain.StatusOpen
		if committed {
			status = domain.StatusClosed
		}
		return store.InsertTask(ctx, domain.Task{
			ID: ids.NewTaskID(), ApartmentID: apartmentID, Kind: domain.KindReading,
			Status: status, Month: month, DueOn: due, MeterID: meterID,
		})
	}
	if err != nil {
		return fmt.Errorf("load reading task: %w", err)
	}
	if committed && task.Status == domain.StatusOpen {
		return store.CloseTask(ctx, task.ID)
	}
	return nil
}
