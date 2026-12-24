package app

import (
	"context"
	"errors"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/domain"
)

// Store persists the calendar projection and tasks.
type Store interface {
	UpsertApartment(ctx context.Context, apartmentID domain.ApartmentID) error
	ListApartments(ctx context.Context) ([]domain.ApartmentID, error)
	UpsertMeter(ctx context.Context, apartmentID domain.ApartmentID, meterID domain.MeterID) error
	ListMeters(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.MeterID, error)
	GetMeter(ctx context.Context, meterID domain.MeterID) (domain.ApartmentID, error)
	UpsertCommittedReading(ctx context.Context, meterID domain.MeterID, month domain.Month) error
	HasCommittedReading(ctx context.Context, meterID domain.MeterID, month domain.Month) (bool, error)
	UpsertSettledPayment(ctx context.Context, apartmentID domain.ApartmentID, month domain.Month) error
	HasSettledPayment(ctx context.Context, apartmentID domain.ApartmentID, month domain.Month) (bool, error)
	UpsertDocumentFact(ctx context.Context, fact domain.DocumentFact) error
	GetDocumentFact(ctx context.Context, documentID domain.DocumentID) (domain.DocumentFact, error)
	InsertTask(ctx context.Context, task domain.Task) error
	GetTask(ctx context.Context, id domain.TaskID) (domain.Task, error)
	GetReadingTask(ctx context.Context, apartmentID domain.ApartmentID, meterID domain.MeterID, month domain.Month) (domain.Task, error)
	GetPaymentTask(ctx context.Context, apartmentID domain.ApartmentID, month domain.Month) (domain.Task, error)
	GetDocumentTask(ctx context.Context, documentID domain.DocumentID) (domain.Task, error)
	ListMonthTasks(ctx context.Context, apartmentID domain.ApartmentID, month domain.Month) ([]domain.Task, error)
	CloseTask(ctx context.Context, id domain.TaskID) error
	RescheduleDocumentTask(ctx context.Context, id domain.TaskID, month domain.Month, dueOn domain.Date) error
	ListOpenDueTasks(ctx context.Context, from, to domain.Date) ([]domain.Task, error)
	ListOpenReadingTasks(ctx context.Context) ([]domain.Task, error)
}

// Membership authorizes apartment access and lists who is present now.
type Membership interface {
	Authorize(ctx context.Context, apartmentID domain.ApartmentID, userID domain.UserID) (domain.Role, error)
	ListMembers(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Member, int, error)
}

// Apartments distinguishes an unknown apartment from a non-member.
type Apartments interface {
	Lookup(ctx context.Context, userID domain.UserID, apartmentID domain.ApartmentID) error
}

// ApartmentCatalog lists active apartments so sweep can open a payment task
// before anyone lists tasks or registers a meter.
type ApartmentCatalog interface {
	ListActive(ctx context.Context) ([]domain.ApartmentID, error)
}

// Events writes calendar facts on the current transaction.
type Events interface {
	TaskDue(ctx context.Context, due TaskDue) error
	MaintenanceCompleted(ctx context.Context, done MaintenanceCompleted) error
}

// MaintenanceCompleted is the outbox payload history appends.
type MaintenanceCompleted struct {
	TaskID      domain.TaskID
	ApartmentID domain.ApartmentID
	Title       string
}

// TaskDue is the outbox payload. Recipients are already resolved.
type TaskDue struct {
	TaskID       domain.TaskID
	ApartmentID  domain.ApartmentID
	Kind         domain.Kind
	Type         string
	DueOn        domain.Date
	RecipientIDs []domain.UserID
}

// Clock supplies the current calendar day.
type Clock interface {
	Today() domain.Date
	Now() time.Time
}

// IDGenerator issues task ids.
type IDGenerator interface {
	NewTaskID() domain.TaskID
}

// TxManager runs fn in one database transaction.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(context.Context) error) error
}

// ErrNotFound is returned by Store when a row is missing.
var ErrNotFound = errors.New("not found")

const (
	EventMeterRegistered      = "meter.registered"
	EventReadingCommitted     = "reading.committed"
	EventPaymentSettled       = "payment.settled"
	EventDocumentDated        = "document.dated"
	EventTaskDue              = "task.due"
	EventMaintenanceCompleted = "maintenance.completed"
)
