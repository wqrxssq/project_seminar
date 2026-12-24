package app

import (
	"context"
	"fmt"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/domain"
)

// TaskDue is the calendar outbox payload. Recipients are already resolved.
type TaskDue struct {
	TaskID       string
	Type         string
	DueOn        string
	RecipientIDs []string
}

// DeliverTaskDue sends at most one push per user, task, local due day, and type.
type DeliverTaskDue struct {
	store   Store
	devices Devices
	sender  PushSender
	clock   Clock
	tx      TxManager
}

func NewDeliverTaskDue(store Store, devices Devices, sender PushSender, clock Clock, tx TxManager) *DeliverTaskDue {
	return &DeliverTaskDue{store: store, devices: devices, sender: sender, clock: clock, tx: tx}
}

func (uc *DeliverTaskDue) Handle(ctx context.Context, in TaskDue) error {
	taskID, err := domain.ParseTaskID(in.TaskID)
	if err != nil {
		return err
	}
	kind, err := domain.ParseType(in.Type)
	if err != nil {
		return err
	}
	dueOn, err := domain.ParseDate(in.DueOn)
	if err != nil {
		return err
	}
	now := uc.clock.Now()
	for _, raw := range in.RecipientIDs {
		userID, err := domain.ParseUserID(raw)
		if err != nil {
			return err
		}
		if err := uc.deliverOne(ctx, userID, taskID, kind, dueOn, now); err != nil {
			return err
		}
	}
	return nil
}

func (uc *DeliverTaskDue) deliverOne(
	ctx context.Context,
	userID domain.UserID,
	taskID domain.TaskID,
	kind domain.Type,
	dueOn domain.Date,
	now time.Time,
) error {
	prefs, err := NewGetPreferences(uc.store).Handle(ctx, string(userID))
	if err != nil {
		return err
	}
	if !prefs.Enabled(kind) {
		return nil
	}
	devices, err := uc.devices.ListUserDevices(ctx, userID)
	if err != nil {
		return fmt.Errorf("list devices: %w", err)
	}
	if len(devices) == 0 {
		return nil
	}
	local, err := domain.LocalDay(now, devices[0].Timezone)
	if err != nil {
		return err
	}
	if local != dueOn {
		return nil
	}
	delivery := domain.Delivery{
		UserID: userID, TaskID: taskID, LocalDueDay: dueOn, Type: kind,
		CollapseID: domain.CollapseID(userID, taskID, dueOn, kind),
	}
	var inserted bool
	if err := uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		ok, insertErr := uc.store.InsertDelivery(ctx, delivery)
		inserted = ok
		return insertErr
	}); err != nil {
		return fmt.Errorf("record delivery: %w", err)
	}
	if !inserted {
		return nil
	}
	for i := range devices {
		device := devices[i]
		if err := uc.sender.Send(ctx, Push{
			UserID: userID, TaskID: taskID, Type: kind, CollapseID: delivery.CollapseID,
			Platform: device.Platform, Token: device.PushToken,
		}); err != nil {
			_ = uc.store.DeleteDelivery(ctx, delivery)
			return fmt.Errorf("send push: %w", err)
		}
	}
	return nil
}
