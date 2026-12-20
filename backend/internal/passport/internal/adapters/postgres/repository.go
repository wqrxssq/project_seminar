// Package postgres implements app.Store on the passport database.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/adapters/postgres/sqlcgen"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
	platformpg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
)

var _ app.Store = (*Repository)(nil)

// Repository reads and writes apartments. Owner is not stored here.
type Repository struct {
	db sqlcgen.DBTX
}

func NewRepository(db sqlcgen.DBTX) *Repository {
	return &Repository{db: db}
}

func (r *Repository) queries(ctx context.Context) *sqlcgen.Queries {
	return sqlcgen.New(platformpg.DB(ctx, r.db))
}

func (r *Repository) Insert(ctx context.Context, apt domain.Apartment) error {
	id, err := uuid.Parse(string(apt.ID))
	if err != nil {
		return domain.ErrInvalidApartmentID
	}
	if err := r.queries(ctx).InsertApartment(ctx, sqlcgen.InsertApartmentParams{
		ID:     id,
		Status: string(apt.Status),
	}); err != nil {
		return fmt.Errorf("insert apartment: %w", err)
	}
	return nil
}

func (r *Repository) Get(ctx context.Context, id domain.ApartmentID) (domain.Apartment, error) {
	uid, err := uuid.Parse(string(id))
	if err != nil {
		return domain.Apartment{}, app.ErrNotFound
	}
	row, err := r.queries(ctx).GetApartment(ctx, uid)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Apartment{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Apartment{}, fmt.Errorf("get apartment: %w", err)
	}
	return apartmentFromRow(row.ID, row.Status)
}

func (r *Repository) Activate(ctx context.Context, id domain.ApartmentID) error {
	uid, err := uuid.Parse(string(id))
	if err != nil {
		return domain.ErrInvalidApartmentID
	}
	n, err := r.queries(ctx).ActivateApartment(ctx, uid)
	if err != nil {
		return fmt.Errorf("activate apartment: %w", err)
	}
	if n == 0 {
		return app.ErrNotFound
	}
	return nil
}

func (r *Repository) DeleteProvisioning(ctx context.Context, id domain.ApartmentID) error {
	uid, err := uuid.Parse(string(id))
	if err != nil {
		return domain.ErrInvalidApartmentID
	}
	if err := r.queries(ctx).DeleteProvisioningApartment(ctx, uid); err != nil {
		return fmt.Errorf("delete provisioning apartment: %w", err)
	}
	return nil
}

func (r *Repository) ListActiveByIDs(ctx context.Context, ids []domain.ApartmentID) ([]domain.Apartment, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	uids := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		uid, err := uuid.Parse(string(id))
		if err != nil {
			return nil, domain.ErrInvalidApartmentID
		}
		uids = append(uids, uid)
	}
	rows, err := r.queries(ctx).ListActiveApartmentsByIDs(ctx, uids)
	if err != nil {
		return nil, fmt.Errorf("list apartments: %w", err)
	}
	out := make([]domain.Apartment, 0, len(rows))
	for _, row := range rows {
		apt, err := apartmentFromRow(row.ID, row.Status)
		if err != nil {
			return nil, err
		}
		out = append(out, apt)
	}
	return out, nil
}

func apartmentFromRow(id uuid.UUID, status string) (domain.Apartment, error) {
	st, err := domain.ParseStatus(status)
	if err != nil {
		return domain.Apartment{}, err
	}
	return domain.Apartment{ID: domain.ApartmentID(id.String()), Status: st}, nil
}
