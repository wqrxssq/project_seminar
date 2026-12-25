package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/wqrxssq/project_seminar/backend/internal/payments/internal/adapters/postgres/sqlcgen"
	"github.com/wqrxssq/project_seminar/backend/internal/payments/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/payments/internal/domain"
	platformpg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
)

var _ app.Store = (*Repository)(nil)

// Repository reads and writes month markers.
type Repository struct {
	db sqlcgen.DBTX
}

func NewRepository(db sqlcgen.DBTX) *Repository {
	return &Repository{db: db}
}

func (r *Repository) queries(ctx context.Context) *sqlcgen.Queries {
	return sqlcgen.New(platformpg.DB(ctx, r.db))
}

func (r *Repository) GetPayment(ctx context.Context, apartmentID domain.ApartmentID, month domain.Month) (domain.Payment, error) {
	apt, err := uuid.Parse(string(apartmentID))
	if err != nil {
		return domain.Payment{}, domain.ErrInvalidApartmentID
	}
	row, err := r.queries(ctx).GetPayment(ctx, sqlcgen.GetPaymentParams{ApartmentID: apt, Month: string(month)})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Payment{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Payment{}, fmt.Errorf("get payment: %w", err)
	}
	return paymentFrom(row), nil
}

func (r *Repository) UpsertPayment(ctx context.Context, payment domain.Payment) error {
	apt, err := uuid.Parse(string(payment.ApartmentID))
	if err != nil {
		return domain.ErrInvalidApartmentID
	}
	var receipt pgtype.UUID
	if payment.ReceiptObjectID != "" {
		id, parseErr := uuid.Parse(string(payment.ReceiptObjectID))
		if parseErr != nil {
			return domain.ErrInvalidFile
		}
		receipt = pgtype.UUID{Bytes: id, Valid: true}
	}
	var confirmed pgtype.Timestamptz
	if !payment.ConfirmedAt.IsZero() {
		confirmed = pgtype.Timestamptz{Time: payment.ConfirmedAt, Valid: true}
	}
	if err := r.queries(ctx).UpsertPayment(ctx, sqlcgen.UpsertPaymentParams{
		ApartmentID: apt, Month: string(payment.Month), Status: string(payment.Status),
		ReceiptObjectID: receipt, ConfirmedAt: confirmed,
	}); err != nil {
		return fmt.Errorf("upsert payment: %w", err)
	}
	return nil
}

func (r *Repository) UpsertUpload(ctx context.Context, apartmentID domain.ApartmentID, month domain.Month, objectID domain.ObjectID) error {
	apt, err := uuid.Parse(string(apartmentID))
	if err != nil {
		return domain.ErrInvalidApartmentID
	}
	obj, err := uuid.Parse(string(objectID))
	if err != nil {
		return domain.ErrInvalidFile
	}
	if err := r.queries(ctx).UpsertUpload(ctx, sqlcgen.UpsertUploadParams{
		ApartmentID: apt, Month: string(month), ObjectID: obj,
	}); err != nil {
		return fmt.Errorf("upsert receipt upload: %w", err)
	}
	return nil
}

func (r *Repository) GetUploadByObject(ctx context.Context, objectID domain.ObjectID) (app.Upload, error) {
	obj, err := uuid.Parse(string(objectID))
	if err != nil {
		return app.Upload{}, domain.ErrInvalidFile
	}
	row, err := r.queries(ctx).GetUploadByObject(ctx, obj)
	if errors.Is(err, pgx.ErrNoRows) {
		return app.Upload{}, app.ErrNotFound
	}
	if err != nil {
		return app.Upload{}, fmt.Errorf("get receipt upload: %w", err)
	}
	return app.Upload{
		ApartmentID: domain.ApartmentID(row.ApartmentID.String()),
		Month:       domain.Month(row.Month),
		ObjectID:    domain.ObjectID(row.ObjectID.String()),
	}, nil
}

func (r *Repository) DeleteUploadByObject(ctx context.Context, objectID domain.ObjectID) error {
	obj, err := uuid.Parse(string(objectID))
	if err != nil {
		return domain.ErrInvalidFile
	}
	if err := r.queries(ctx).DeleteUploadByObject(ctx, obj); err != nil {
		return fmt.Errorf("delete receipt upload: %w", err)
	}
	return nil
}

func paymentFrom(row sqlcgen.Payment) domain.Payment {
	got := domain.Payment{
		ApartmentID: domain.ApartmentID(row.ApartmentID.String()),
		Month:       domain.Month(row.Month),
		Status:      domain.Status(row.Status),
	}
	if row.ReceiptObjectID.Valid {
		got.ReceiptObjectID = domain.ObjectID(uuid.UUID(row.ReceiptObjectID.Bytes).String())
	}
	if row.ConfirmedAt.Valid {
		got.ConfirmedAt = row.ConfirmedAt.Time
	}
	return got
}
