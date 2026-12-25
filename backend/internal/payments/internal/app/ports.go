package app

import (
	"context"
	"errors"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/payments/internal/domain"
)

// Store persists month markers and pending receipt uploads.
type Store interface {
	GetPayment(ctx context.Context, apartmentID domain.ApartmentID, month domain.Month) (domain.Payment, error)
	UpsertPayment(ctx context.Context, payment domain.Payment) error
	UpsertUpload(ctx context.Context, apartmentID domain.ApartmentID, month domain.Month, objectID domain.ObjectID) error
	GetUploadByObject(ctx context.Context, objectID domain.ObjectID) (Upload, error)
	DeleteUploadByObject(ctx context.Context, objectID domain.ObjectID) error
}

// Upload is a receipt waiting for object.committed.
type Upload struct {
	ApartmentID domain.ApartmentID
	Month       domain.Month
	ObjectID    domain.ObjectID
}

// Membership authorizes apartment access and lists who is present now.
type Membership interface {
	Authorize(ctx context.Context, apartmentID domain.ApartmentID, userID domain.UserID) (domain.Role, error)
	ListMembers(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Member, error)
}

// Media reserves a receipt object and returns a presigned PUT.
type Media interface {
	ReserveReceipt(ctx context.Context, apartmentID domain.ApartmentID, file domain.FileIntent) (ReservedFile, error)
}

// ReservedFile is the object id and the upload the phone must complete.
type ReservedFile struct {
	ObjectID domain.ObjectID
	Upload   PresignedUpload
}

// PresignedUpload is the PUT the phone sends to object storage.
type PresignedUpload struct {
	Method    string
	URL       string
	Headers   map[string]string
	ExpiresAt string
}

// WriteResult is the receipt response: waiting for bytes.
type WriteResult struct {
	Status string
	Upload PresignedUpload
}

// Events writes payment.settled on the current transaction.
type Events interface {
	PaymentSettled(ctx context.Context, payment domain.Payment) error
}

// Clock supplies confirmation time.
type Clock interface {
	Now() time.Time
}

// TxManager runs fn in one database transaction.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(context.Context) error) error
}

// ErrNotFound is returned by Store when a row is missing.
var ErrNotFound = errors.New("not found")

const (
	// EventPaymentSettled closes the calendar payment task and appends history.
	EventPaymentSettled = "payment.settled"
	// EventObjectCommitted is emitted by media after the bytes match the reservation.
	EventObjectCommitted = "object.committed"
	// EventObjectRejected is emitted by media when size, type, or hash fail.
	EventObjectRejected = "object.rejected"
)
