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

func (r *Repository) GetRecord(ctx context.Context, userID domain.UserID) (domain.Record, error) {
	uid, err := uuid.Parse(string(userID))
	if err != nil {
		return domain.Record{}, domain.ErrInvalidUserID
	}
	row, err := r.queries(ctx).GetEntitlement(ctx, uid)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Record{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Record{}, fmt.Errorf("get entitlement: %w", err)
	}
	plan, err := domain.ParsePlan(row.Plan)
	if err != nil {
		return domain.Record{}, err
	}
	rec := domain.Record{Plan: plan}
	if row.ExpiresAt.Valid {
		rec.ExpiresAt = row.ExpiresAt.Time.UTC()
	}
	return rec, nil
}

func (r *Repository) GrantPremium(ctx context.Context, userID domain.UserID, store domain.Store, receipt string, expiresAt time.Time) error {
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
	if err := q.UpsertPremium(ctx, sqlcgen.UpsertPremiumParams{
		UserID:    uid,
		ExpiresAt: timestamptz(expiresAt),
	}); err != nil {
		return fmt.Errorf("upsert premium: %w", err)
	}
	return nil
}

func (r *Repository) SetPremiumUntil(ctx context.Context, userID domain.UserID, expiresAt time.Time) error {
	uid, err := uuid.Parse(string(userID))
	if err != nil {
		return domain.ErrInvalidUserID
	}
	if err := r.queries(ctx).UpsertPremium(ctx, sqlcgen.UpsertPremiumParams{
		UserID:    uid,
		ExpiresAt: timestamptz(expiresAt),
	}); err != nil {
		return fmt.Errorf("renew premium: %w", err)
	}
	return nil
}

func (r *Repository) RevokePremium(ctx context.Context, userID domain.UserID) error {
	uid, err := uuid.Parse(string(userID))
	if err != nil {
		return domain.ErrInvalidUserID
	}
	if err := r.queries(ctx).RevokePremium(ctx, uid); err != nil {
		return fmt.Errorf("revoke premium: %w", err)
	}
	return nil
}

func (r *Repository) UserByReceipt(ctx context.Context, store domain.Store, receipt string) (domain.UserID, error) {
	uid, err := r.queries(ctx).GetReceiptUser(ctx, sqlcgen.GetReceiptUserParams{
		Store:   string(store),
		Receipt: receipt,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", app.ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("get receipt user: %w", err)
	}
	return domain.UserID(uid.String()), nil
}

func (r *Repository) RememberNotification(ctx context.Context, store domain.Store, notificationID string) error {
	// Unique violation inside WithinTx aborts the transaction, so a replay
	// must not raise 23505: ON CONFLICT keeps the unit of work commitable.
	n, err := r.queries(ctx).InsertNotification(ctx, sqlcgen.InsertNotificationParams{
		Store:          string(store),
		NotificationID: notificationID,
	})
	if err != nil {
		return fmt.Errorf("insert notification: %w", err)
	}
	if n == 0 {
		return app.ErrNotificationSeen
	}
	return nil
}

func (r *Repository) ExpirePremium(ctx context.Context, userID domain.UserID, expiresAt time.Time) error {
	uid, err := uuid.Parse(string(userID))
	if err != nil {
		return domain.ErrInvalidUserID
	}
	if err := r.queries(ctx).ExpireEntitlement(ctx, sqlcgen.ExpireEntitlementParams{
		UserID:    uid,
		ExpiresAt: timestamptz(expiresAt),
	}); err != nil {
		return fmt.Errorf("expire premium: %w", err)
	}
	return nil
}

func timestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t.UTC(), Valid: true}
}
