// Package postgres implements app.Store on the media database.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/adapters/postgres/sqlcgen"
	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/domain"
	platformpg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
)

var _ app.Store = (*Repository)(nil)

// Repository reads and writes object reservations.
type Repository struct {
	db sqlcgen.DBTX
}

func NewRepository(db sqlcgen.DBTX) *Repository {
	return &Repository{db: db}
}

func (r *Repository) queries(ctx context.Context) *sqlcgen.Queries {
	return sqlcgen.New(platformpg.DB(ctx, r.db))
}

func (r *Repository) Insert(ctx context.Context, obj domain.Object) error {
	id, err := uuid.Parse(string(obj.ID))
	if err != nil {
		return domain.ErrInvalidObjectID
	}
	apt, err := uuid.Parse(string(obj.ApartmentID))
	if err != nil {
		return domain.ErrInvalidApartmentID
	}
	if err := r.queries(ctx).InsertObject(ctx, sqlcgen.InsertObjectParams{
		ID: id, ApartmentID: apt, Purpose: obj.Purpose, ObjectKey: obj.Key,
		ContentType: obj.ContentType, DeclaredSize: obj.DeclaredSize,
	}); err != nil {
		return fmt.Errorf("insert object: %w", err)
	}
	return nil
}

func (r *Repository) Get(ctx context.Context, id domain.ObjectID) (domain.Object, error) {
	uid, err := uuid.Parse(string(id))
	if err != nil {
		return domain.Object{}, domain.ErrInvalidObjectID
	}
	row, err := r.queries(ctx).GetObject(ctx, uid)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Object{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Object{}, fmt.Errorf("get object: %w", err)
	}
	obj := domain.Object{
		ID: id, ApartmentID: domain.ApartmentID(row.ApartmentID.String()), Purpose: row.Purpose,
		Key: row.ObjectKey, ContentType: row.ContentType, DeclaredSize: row.DeclaredSize,
		Status: row.Status, RejectReason: row.RejectReason,
	}
	if row.ActualSize != nil {
		obj.ActualSize = *row.ActualSize
	}
	if row.Sha256 != nil {
		obj.SHA256 = *row.Sha256
	}
	return obj, nil
}

func (r *Repository) MarkCommitted(ctx context.Context, id domain.ObjectID, key string, size int64, sha256 string) error {
	uid, err := uuid.Parse(string(id))
	if err != nil {
		return domain.ErrInvalidObjectID
	}
	n, err := r.queries(ctx).MarkCommitted(ctx, sqlcgen.MarkCommittedParams{
		ID: uid, ObjectKey: key, ActualSize: &size, Sha256: &sha256,
	})
	if err != nil {
		return fmt.Errorf("mark committed: %w", err)
	}
	if n == 0 {
		return app.ErrNotFound
	}
	return nil
}

func (r *Repository) MarkRejected(ctx context.Context, id domain.ObjectID, reason string) error {
	uid, err := uuid.Parse(string(id))
	if err != nil {
		return domain.ErrInvalidObjectID
	}
	if err := r.queries(ctx).MarkRejected(ctx, sqlcgen.MarkRejectedParams{ID: uid, RejectReason: reason}); err != nil {
		return fmt.Errorf("mark rejected: %w", err)
	}
	return nil
}
