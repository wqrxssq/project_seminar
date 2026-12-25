// Package postgres implements app.Store on the billing database.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/adapters/postgres/sqlcgen"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
	platformpg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
)

const uniqueViolation = "23505"

var _ app.Store = (*Repository)(nil)

// Repository reads entitlements and unique store receipts.
type Repository struct {
	db sqlcgen.DBTX
}

func NewRepository(db sqlcgen.DBTX) *Repository {
	return &Repository{db: db}
}

func (r *Repository) queries(ctx context.Context) *sqlcgen.Queries {
	return sqlcgen.New(platformpg.DB(ctx, r.db))
}

func (r *Repository) GetPlan(ctx context.Context, userID domain.UserID) (domain.Plan, error) {
	uid, err := uuid.Parse(string(userID))
	if err != nil {
		return "", domain.ErrInvalidUserID
	}
	row, err := r.queries(ctx).GetEntitlement(ctx, uid)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", app.ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("get entitlement: %w", err)
	}
	plan, err := domain.ParsePlan(row.Plan)
	if err != nil {
		return "", err
	}
	return plan, nil
}

func (r *Repository) GrantPremium(ctx context.Context, userID domain.UserID, store domain.Store, receipt string) error {
	uid, err := uuid.Parse(string(userID))
	if err != nil {
		return domain.ErrInvalidUserID
	}
	q := r.queries(ctx)
	if err := q.InsertReceipt(ctx, sqlcgen.InsertReceiptParams{
		Store:   string(store),
		Receipt: receipt,
		UserID:  uid,
	}); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return domain.ErrReceiptUsed
		}
		return fmt.Errorf("insert receipt: %w", err)
	}
	// Temporary until the use case owns the monthly clock: schema now requires expires_at.
	expires := pgtype.Timestamptz{Time: time.Now().UTC().AddDate(0, 1, 0), Valid: true}
	if err := q.UpsertPremium(ctx, sqlcgen.UpsertPremiumParams{UserID: uid, ExpiresAt: expires}); err != nil {
		return fmt.Errorf("upsert premium: %w", err)
	}
	return nil
}
