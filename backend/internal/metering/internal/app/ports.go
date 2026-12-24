// Package app holds metering use cases and the ports they need.
package app

import (
	"context"
	"errors"

	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/domain"
)

// Store persists meters, committed readings, and pending photo uploads.
type Store interface {
	InsertMeter(ctx context.Context, meter domain.Meter) error
	ListMeters(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Meter, error)
	GetMeter(ctx context.Context, apartmentID domain.ApartmentID, meterID domain.MeterID) (domain.Meter, error)
	ListReadings(ctx context.Context, meterID domain.MeterID) ([]domain.Reading, error)
	GetReading(ctx context.Context, meterID domain.MeterID, month domain.Month) (domain.Reading, error)
	UpsertReading(ctx context.Context, reading domain.Reading) error
	UpsertUpload(ctx context.Context, reading domain.Reading) error
	GetUploadByObject(ctx context.Context, objectID domain.ObjectID) (domain.Reading, error)
	DeleteUpload(ctx context.Context, meterID domain.MeterID, month domain.Month) error
	DeleteUploadByObject(ctx context.Context, objectID domain.ObjectID) error
}

// Membership is the access service metering must ask before returning data.
type Membership interface {
	Authorize(ctx context.Context, apartmentID domain.ApartmentID, userID domain.UserID) (domain.Role, error)
	ListMembers(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Member, error)
}

// Media reserves a photo object and returns a presigned PUT.
type Media interface {
	ReservePhoto(ctx context.Context, apartmentID domain.ApartmentID, photo domain.PhotoIntent) (ReservedPhoto, error)
}

// ReservedPhoto is the object id and the upload the phone must complete.
type ReservedPhoto struct {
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

// Events writes meter.registered and reading.committed on the current transaction.
type Events interface {
	MeterRegistered(ctx context.Context, meter domain.Meter) error
	ReadingCommitted(ctx context.Context, apartmentID domain.ApartmentID, reading domain.Reading) error
}

// IDGenerator issues meter ids.
type IDGenerator interface {
	NewMeterID() domain.MeterID
}

// TxManager runs fn in one database transaction.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(context.Context) error) error
}

// ErrNotFound is returned by Store when a row is missing.
var ErrNotFound = errors.New("not found")
