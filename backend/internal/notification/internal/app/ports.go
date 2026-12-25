package app

import (
	"context"
	"errors"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/domain"
)

// Store persists type switches and unique deliveries.
type Store interface {
	GetPreferences(ctx context.Context, userID domain.UserID) (domain.Preferences, error)
	UpsertPreferences(ctx context.Context, userID domain.UserID, prefs domain.Preferences) (domain.Preferences, error)
	InsertDelivery(ctx context.Context, delivery domain.Delivery) (bool, error)
	DeleteDelivery(ctx context.Context, delivery domain.Delivery) error
	ListDeliveries(ctx context.Context) ([]domain.Delivery, error)
}

// Devices reads identity tokens at send time.
type Devices interface {
	ListUserDevices(ctx context.Context, userID domain.UserID) ([]domain.Device, error)
}

// Push is one outbound notification. Token stays inside the adapter.
type Push struct {
	UserID     domain.UserID
	TaskID     domain.TaskID
	Type       domain.Type
	CollapseID string
	Platform   string
	Token      string
}

// PushSender delivers through APNs, FCM, or the local fake.
type PushSender interface {
	Send(ctx context.Context, push Push) error
}

// Clock supplies the current instant for the local due day.
type Clock interface {
	Now() time.Time
}

// TxManager runs fn in one database transaction.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(context.Context) error) error
}

// ErrNotFound is returned by Store when a preferences row is missing.
var ErrNotFound = errors.New("not found")

const EventTaskDue = "task.due"
