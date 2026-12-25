// Package postgres implements app.Store on the notification database.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/adapters/postgres/sqlcgen"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/domain"
	platformpg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
)

var _ app.Store = (*Repository)(nil)

// Repository reads and writes preferences and deliveries.
type Repository struct {
	db sqlcgen.DBTX
}

func NewRepository(db sqlcgen.DBTX) *Repository {
	return &Repository{db: db}
}

func (r *Repository) queries(ctx context.Context) *sqlcgen.Queries {
	return sqlcgen.New(platformpg.DB(ctx, r.db))
}

func (r *Repository) GetPreferences(ctx context.Context, userID domain.UserID) (domain.Preferences, error) {
	id, err := uuid.Parse(string(userID))
	if err != nil {
		return domain.Preferences{}, domain.ErrInvalidUserID
	}
	row, err := r.queries(ctx).GetPreferences(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Preferences{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Preferences{}, fmt.Errorf("get preferences: %w", err)
	}
	return domain.Preferences{
		Readings: row.Readings, Payments: row.Payments,
		Maintenance: row.Maintenance, DocumentDeadlines: row.DocumentDeadlines,
	}, nil
}

func (r *Repository) UpsertPreferences(ctx context.Context, userID domain.UserID, prefs domain.Preferences) (domain.Preferences, error) {
	id, err := uuid.Parse(string(userID))
	if err != nil {
		return domain.Preferences{}, domain.ErrInvalidUserID
	}
	row, err := r.queries(ctx).UpsertPreferences(ctx, sqlcgen.UpsertPreferencesParams{
		UserID: id, Readings: prefs.Readings, Payments: prefs.Payments,
		Maintenance: prefs.Maintenance, DocumentDeadlines: prefs.DocumentDeadlines,
	})
	if err != nil {
		return domain.Preferences{}, fmt.Errorf("upsert preferences: %w", err)
	}
	return domain.Preferences{
		Readings: row.Readings, Payments: row.Payments,
		Maintenance: row.Maintenance, DocumentDeadlines: row.DocumentDeadlines,
	}, nil
}

func (r *Repository) InsertDelivery(ctx context.Context, delivery domain.Delivery) (bool, error) {
	params, err := deliveryParams(delivery)
	if err != nil {
		return false, err
	}
	n, err := r.queries(ctx).InsertDelivery(ctx, sqlcgen.InsertDeliveryParams{
		UserID: params.userID, TaskID: params.taskID, LocalDueDay: params.day,
		Type: string(delivery.Type), CollapseID: delivery.CollapseID,
	})
	if err != nil {
		return false, fmt.Errorf("insert delivery: %w", err)
	}
	return n > 0, nil
}

func (r *Repository) DeleteDelivery(ctx context.Context, delivery domain.Delivery) error {
	params, err := deliveryParams(delivery)
	if err != nil {
		return err
	}
	if err := r.queries(ctx).DeleteDelivery(ctx, sqlcgen.DeleteDeliveryParams{
		UserID: params.userID, TaskID: params.taskID, LocalDueDay: params.day, Type: string(delivery.Type),
	}); err != nil {
		return fmt.Errorf("delete delivery: %w", err)
	}
	return nil
}

func (r *Repository) ListDeliveries(ctx context.Context) ([]domain.Delivery, error) {
	rows, err := r.queries(ctx).ListDeliveries(ctx)
	if err != nil {
		return nil, fmt.Errorf("list deliveries: %w", err)
	}
	out := make([]domain.Delivery, 0, len(rows))
	for i := range rows {
		row := rows[i]
		out = append(out, domain.Delivery{
			UserID: domain.UserID(row.UserID.String()), TaskID: domain.TaskID(row.TaskID.String()),
			LocalDueDay: domain.Date(row.LocalDueDay.Format("2006-01-02")), Type: domain.Type(row.Type),
			CollapseID: row.CollapseID,
		})
	}
	return out, nil
}

type parsedDelivery struct {
	userID uuid.UUID
	taskID uuid.UUID
	day    time.Time
}

func deliveryParams(delivery domain.Delivery) (parsedDelivery, error) {
	userID, err := uuid.Parse(string(delivery.UserID))
	if err != nil {
		return parsedDelivery{}, domain.ErrInvalidUserID
	}
	taskID, err := uuid.Parse(string(delivery.TaskID))
	if err != nil {
		return parsedDelivery{}, domain.ErrInvalidTaskID
	}
	day, err := time.Parse("2006-01-02", string(delivery.LocalDueDay))
	if err != nil {
		return parsedDelivery{}, domain.ErrInvalidDate
	}
	return parsedDelivery{userID: userID, taskID: taskID, day: day}, nil
}
