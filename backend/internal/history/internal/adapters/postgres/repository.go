package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/adapters/postgres/sqlcgen"
	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/domain"
	platformpg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
)

var _ app.Store = (*Repository)(nil)

// Repository reads and writes the Premium feed.
type Repository struct {
	db sqlcgen.DBTX
}

func NewRepository(db sqlcgen.DBTX) *Repository {
	return &Repository{db: db}
}

func (r *Repository) queries(ctx context.Context) *sqlcgen.Queries {
	return sqlcgen.New(platformpg.DB(ctx, r.db))
}

func (r *Repository) Insert(ctx context.Context, entry domain.Entry) error {
	id, err := uuid.Parse(string(entry.ID))
	if err != nil {
		return fmt.Errorf("history id: %w", err)
	}
	apt, err := uuid.Parse(string(entry.ApartmentID))
	if err != nil {
		return domain.ErrInvalidApartmentID
	}
	if err := r.queries(ctx).InsertEntry(ctx, sqlcgen.InsertEntryParams{
		ID: id, ApartmentID: apt, Kind: string(entry.Kind), At: entry.At, Text: entry.Text, SourceKey: entry.SourceKey,
	}); err != nil {
		return fmt.Errorf("insert history: %w", err)
	}
	return nil
}

func (r *Repository) List(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Entry, error) {
	apt, err := uuid.Parse(string(apartmentID))
	if err != nil {
		return nil, domain.ErrInvalidApartmentID
	}
	rows, err := r.queries(ctx).ListEntries(ctx, apt)
	if err != nil {
		return nil, fmt.Errorf("list history: %w", err)
	}
	out := make([]domain.Entry, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.Entry{
			ID: domain.EntryID(row.ID.String()), ApartmentID: domain.ApartmentID(row.ApartmentID.String()),
			Kind: domain.Kind(row.Kind), At: row.At, Text: row.Text, SourceKey: row.SourceKey,
		})
	}
	return out, nil
}
