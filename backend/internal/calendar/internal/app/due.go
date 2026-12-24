package app

import (
	"context"
	"fmt"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/domain"
)

// Sweep opens the current month and closes tasks whose facts already arrived.
type Sweep struct {
	store   Store
	catalog ApartmentCatalog
	ids     IDGenerator
	clock   Clock
	tx      TxManager
}

func NewSweep(store Store, catalog ApartmentCatalog, ids IDGenerator, clock Clock, tx TxManager) *Sweep {
	return &Sweep{store: store, catalog: catalog, ids: ids, clock: clock, tx: tx}
}

func (uc *Sweep) Handle(ctx context.Context) error {
	apartments, err := uc.catalog.ListActive(ctx)
	if err != nil {
		return fmt.Errorf("list apartments: %w", err)
	}
	month := domain.MonthOf(uc.clock.Today())
	for _, apartmentID := range apartments {
		if err := uc.tx.WithinTx(ctx, func(ctx context.Context) error {
			return ensureMonth(ctx, uc.store, uc.ids, apartmentID, month)
		}); err != nil {
			return err
		}
	}
	open, err := uc.store.ListOpenReadingTasks(ctx)
	if err != nil {
		return fmt.Errorf("open reading tasks: %w", err)
	}
	for i := range open {
		task := open[i]
		committed, err := uc.store.HasCommittedReading(ctx, task.MeterID, task.Month)
		if err != nil {
			return fmt.Errorf("committed reading: %w", err)
		}
		if committed {
			if err := uc.store.CloseTask(ctx, task.ID); err != nil {
				return fmt.Errorf("close reading task: %w", err)
			}
		}
	}
	return nil
}

// RequestDue asks membership who to notify now and writes task.due.
type RequestDue struct {
	store      Store
	membership Membership
	events     Events
	clock      Clock
	tx         TxManager
}

func NewRequestDue(store Store, membership Membership, events Events, clock Clock, tx TxManager) *RequestDue {
	return &RequestDue{store: store, membership: membership, events: events, clock: clock, tx: tx}
}

func (uc *RequestDue) Handle(ctx context.Context) error {
	today, err := time.Parse("2006-01-02", string(uc.clock.Today()))
	if err != nil {
		return fmt.Errorf("today: %w", err)
	}
	from := domain.Date(today.AddDate(0, 0, -1).Format("2006-01-02"))
	to := domain.Date(today.AddDate(0, 0, 1).Format("2006-01-02"))
	tasks, err := uc.store.ListOpenDueTasks(ctx, from, to)
	if err != nil {
		return fmt.Errorf("due tasks: %w", err)
	}
	for i := range tasks {
		task := tasks[i]
		if task.Status != domain.StatusOpen {
			continue
		}
		members, generation, err := uc.membership.ListMembers(ctx, task.ApartmentID)
		if err != nil {
			return fmt.Errorf("list members: %w", err)
		}
		var fact domain.DocumentFact
		if task.Kind == domain.KindDocument {
			fact, err = uc.store.GetDocumentFact(ctx, task.DocumentID)
			if err != nil {
				return fmt.Errorf("document fact: %w", err)
			}
		}
		recipients := domain.Recipients(task, members, fact, generation)
		due := TaskDue{
			TaskID: task.ID, ApartmentID: task.ApartmentID, Kind: task.Kind,
			Type: domain.PushType(task.Kind), DueOn: task.DueOn, RecipientIDs: recipients,
		}
		if err := uc.tx.WithinTx(ctx, func(ctx context.Context) error {
			return uc.events.TaskDue(ctx, due)
		}); err != nil {
			return fmt.Errorf("task.due: %w", err)
		}
	}
	return nil
}
