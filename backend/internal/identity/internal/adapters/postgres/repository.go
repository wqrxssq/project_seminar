// Package postgres implements app.LoginStore on the identity database.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/adapters/postgres/sqlcgen"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
	platformpg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
)

var _ app.LoginStore = (*Repository)(nil)

type Repository struct {
	db sqlcgen.DBTX
}

func NewRepository(db sqlcgen.DBTX) *Repository {
	return &Repository{db: db}
}

func (r *Repository) queries(ctx context.Context) *sqlcgen.Queries {
	return sqlcgen.New(platformpg.DB(ctx, r.db))
}

func (r *Repository) GetSignInCode(ctx context.Context, phone domain.Phone) (app.SignInRecord, error) {
	row, err := r.queries(ctx).GetSignInCode(ctx, string(phone))
	if errors.Is(err, pgx.ErrNoRows) {
		return app.SignInRecord{}, app.ErrNotFound
	}
	if err != nil {
		return app.SignInRecord{}, fmt.Errorf("get sign-in code: %w", err)
	}
	return signInFromRow(row.Phone, row.CodeHash, row.ExpiresAt, row.Attempts, row.SentAt, row.ConsumedAt, row.SendCount, row.WindowStartedAt), nil
}

func (r *Repository) GetSignInCodeForUpdate(ctx context.Context, phone domain.Phone) (app.SignInRecord, error) {
	row, err := r.queries(ctx).GetSignInCodeForUpdate(ctx, string(phone))
	if errors.Is(err, pgx.ErrNoRows) {
		return app.SignInRecord{}, app.ErrNotFound
	}
	if err != nil {
		return app.SignInRecord{}, fmt.Errorf("lock sign-in code: %w", err)
	}
	return signInFromRow(row.Phone, row.CodeHash, row.ExpiresAt, row.Attempts, row.SentAt, row.ConsumedAt, row.SendCount, row.WindowStartedAt), nil
}

func (r *Repository) SaveSignInCode(ctx context.Context, rec app.SignInRecord) error {
	err := r.queries(ctx).UpsertSignInCode(ctx, sqlcgen.UpsertSignInCodeParams{
		Phone:           string(rec.Phone),
		CodeHash:        rec.CodeHash,
		ExpiresAt:       rec.ExpiresAt,
		SentAt:          rec.SentAt,
		SendCount:       int32(rec.SendCount), //nolint:gosec // send cap is 5
		WindowStartedAt: rec.WindowStartedAt,
	})
	if err != nil {
		return fmt.Errorf("save sign-in code: %w", err)
	}
	return nil
}

func (r *Repository) IncrementSignInAttempts(ctx context.Context, phone domain.Phone) (int, error) {
	n, err := r.queries(ctx).IncrementSignInAttempts(ctx, string(phone))
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, app.ErrNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("increment sign-in attempts: %w", err)
	}
	return int(n), nil
}

func (r *Repository) ConsumeSignInCode(ctx context.Context, phone domain.Phone, at time.Time) error {
	n, err := r.queries(ctx).ConsumeSignInCode(ctx, sqlcgen.ConsumeSignInCodeParams{
		Phone:      string(phone),
		ConsumedAt: pgtype.Timestamptz{Time: at, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("consume sign-in code: %w", err)
	}
	if n == 0 {
		return app.ErrNotFound
	}
	return nil
}

func (r *Repository) GetUserByPhone(ctx context.Context, phone domain.Phone) (app.UserRecord, error) {
	row, err := r.queries(ctx).GetUserByPhone(ctx, string(phone))
	if errors.Is(err, pgx.ErrNoRows) {
		return app.UserRecord{}, app.ErrNotFound
	}
	if err != nil {
		return app.UserRecord{}, fmt.Errorf("get user by phone: %w", err)
	}
	return userFromRow(row), nil
}

func (r *Repository) GetUserByID(ctx context.Context, id domain.UserID) (app.UserRecord, error) {
	uid, err := uuid.Parse(string(id))
	if err != nil {
		return app.UserRecord{}, app.ErrNotFound
	}
	row, err := r.queries(ctx).GetUserByID(ctx, uid)
	if errors.Is(err, pgx.ErrNoRows) {
		return app.UserRecord{}, app.ErrNotFound
	}
	if err != nil {
		return app.UserRecord{}, fmt.Errorf("get user by id: %w", err)
	}
	return userFromRow(row), nil
}

func (r *Repository) InsertUser(ctx context.Context, phone domain.Phone) (app.UserRecord, error) {
	row, err := r.queries(ctx).InsertUser(ctx, string(phone))
	if err != nil {
		return app.UserRecord{}, fmt.Errorf("insert user: %w", err)
	}
	return userFromRow(row), nil
}

func (r *Repository) InsertSession(ctx context.Context, userID domain.UserID, refreshHash string, expiresAt time.Time) (app.SessionRecord, error) {
	uid, err := uuid.Parse(string(userID))
	if err != nil {
		return app.SessionRecord{}, fmt.Errorf("parse user id: %w", err)
	}
	row, err := r.queries(ctx).InsertSession(ctx, sqlcgen.InsertSessionParams{
		UserID:      uid,
		RefreshHash: refreshHash,
		ExpiresAt:   expiresAt,
	})
	if err != nil {
		return app.SessionRecord{}, fmt.Errorf("insert session: %w", err)
	}
	return sessionFromRow(row), nil
}

func (r *Repository) GetSessionByRefreshHash(ctx context.Context, hash string) (app.SessionRecord, error) {
	row, err := r.queries(ctx).GetSessionByRefreshHash(ctx, hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return app.SessionRecord{}, app.ErrNotFound
	}
	if err != nil {
		return app.SessionRecord{}, fmt.Errorf("get session by refresh: %w", err)
	}
	return sessionFromRow(row), nil
}

func (r *Repository) GetSessionByRefreshHashForUpdate(ctx context.Context, hash string) (app.SessionRecord, error) {
	row, err := r.queries(ctx).GetSessionByRefreshHashForUpdate(ctx, hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return app.SessionRecord{}, app.ErrNotFound
	}
	if err != nil {
		return app.SessionRecord{}, fmt.Errorf("lock session by refresh: %w", err)
	}
	return sessionFromRow(row), nil
}

func (r *Repository) GetSessionByPrevRefreshHash(ctx context.Context, hash string) (app.SessionRecord, error) {
	row, err := r.queries(ctx).GetSessionByPrevRefreshHash(ctx, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return app.SessionRecord{}, app.ErrNotFound
	}
	if err != nil {
		return app.SessionRecord{}, fmt.Errorf("get session by previous refresh: %w", err)
	}
	return sessionFromRow(row), nil
}

func (r *Repository) GetSessionByID(ctx context.Context, id domain.SessionID) (app.SessionRecord, error) {
	sid, err := uuid.Parse(string(id))
	if err != nil {
		return app.SessionRecord{}, app.ErrNotFound
	}
	row, err := r.queries(ctx).GetSessionByID(ctx, sid)
	if errors.Is(err, pgx.ErrNoRows) {
		return app.SessionRecord{}, app.ErrNotFound
	}
	if err != nil {
		return app.SessionRecord{}, fmt.Errorf("get session: %w", err)
	}
	return sessionFromRow(row), nil
}

func (r *Repository) RotateSessionRefresh(ctx context.Context, id domain.SessionID, newHash, expectedHash string, expiresAt time.Time) error {
	sid, err := uuid.Parse(string(id))
	if err != nil {
		return app.ErrNotFound
	}
	n, err := r.queries(ctx).RotateSessionRefresh(ctx, sqlcgen.RotateSessionRefreshParams{
		ID:            sid,
		RefreshHash:   newHash,
		ExpiresAt:     expiresAt,
		RefreshHash_2: expectedHash,
	})
	if err != nil {
		return fmt.Errorf("rotate refresh: %w", err)
	}
	if n == 0 {
		return app.ErrNotFound
	}
	return nil
}

func (r *Repository) RevokeSession(ctx context.Context, id domain.SessionID, userID domain.UserID, at time.Time) error {
	sid, err := uuid.Parse(string(id))
	if err != nil {
		return app.ErrNotFound
	}
	uid, err := uuid.Parse(string(userID))
	if err != nil {
		return app.ErrNotFound
	}
	n, err := r.queries(ctx).RevokeSession(ctx, sqlcgen.RevokeSessionParams{
		ID:        sid,
		RevokedAt: pgtype.Timestamptz{Time: at, Valid: true},
		UserID:    uid,
	})
	if err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	if n == 0 {
		return app.ErrNotFound
	}
	return nil
}

func (r *Repository) UpsertDevice(ctx context.Context, userID domain.UserID, platform domain.Platform, pushToken, timezone string, at time.Time) error {
	uid, err := uuid.Parse(string(userID))
	if err != nil {
		return fmt.Errorf("parse user id: %w", err)
	}
	err = r.queries(ctx).UpsertDevice(ctx, sqlcgen.UpsertDeviceParams{
		UserID:    uid,
		Platform:  string(platform),
		PushToken: pushToken,
		Timezone:  timezone,
		UpdatedAt: at,
	})
	if err != nil {
		return fmt.Errorf("upsert device: %w", err)
	}
	return nil
}

func (r *Repository) GetDevice(ctx context.Context, userID domain.UserID, platform domain.Platform) (app.DeviceRecord, error) {
	uid, err := uuid.Parse(string(userID))
	if err != nil {
		return app.DeviceRecord{}, fmt.Errorf("parse user id: %w", err)
	}
	row, err := r.queries(ctx).GetDevice(ctx, sqlcgen.GetDeviceParams{UserID: uid, Platform: string(platform)})
	if errors.Is(err, pgx.ErrNoRows) {
		return app.DeviceRecord{}, app.ErrNotFound
	}
	if err != nil {
		return app.DeviceRecord{}, fmt.Errorf("get device: %w", err)
	}
	return deviceFromRow(row.UserID, row.Platform, row.PushToken, row.Timezone, row.UpdatedAt), nil
}

func (r *Repository) ListUserDevices(ctx context.Context, userID domain.UserID) ([]app.DeviceRecord, error) {
	uid, err := uuid.Parse(string(userID))
	if err != nil {
		return nil, fmt.Errorf("parse user id: %w", err)
	}
	rows, err := r.queries(ctx).ListUserDevices(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}
	out := make([]app.DeviceRecord, 0, len(rows))
	for _, row := range rows {
		out = append(out, deviceFromRow(row.UserID, row.Platform, row.PushToken, row.Timezone, row.UpdatedAt))
	}
	return out, nil
}

func deviceFromRow(userID uuid.UUID, platform, pushToken, timezone string, updatedAt time.Time) app.DeviceRecord {
	return app.DeviceRecord{
		UserID:    domain.UserID(userID.String()),
		Platform:  domain.Platform(platform),
		PushToken: pushToken,
		Timezone:  timezone,
		UpdatedAt: updatedAt,
	}
}

func signInFromRow(
	phone, codeHash string,
	expiresAt time.Time,
	attempts int32,
	sentAt time.Time,
	consumedAt pgtype.Timestamptz,
	sendCount int32,
	windowStartedAt time.Time,
) app.SignInRecord {
	return app.SignInRecord{
		Phone:           domain.Phone(phone),
		CodeHash:        codeHash,
		ExpiresAt:       expiresAt,
		Attempts:        int(attempts),
		SentAt:          sentAt,
		Consumed:        consumedAt.Valid,
		SendCount:       int(sendCount),
		WindowStartedAt: windowStartedAt,
	}
}

func userFromRow(row sqlcgen.User) app.UserRecord {
	return app.UserRecord{ID: domain.UserID(row.ID.String()), Phone: domain.Phone(row.Phone)}
}

func sessionFromRow(row sqlcgen.Session) app.SessionRecord {
	prev := ""
	if row.PrevRefreshHash != nil {
		prev = *row.PrevRefreshHash
	}
	return app.SessionRecord{
		ID:              domain.SessionID(row.ID.String()),
		UserID:          domain.UserID(row.UserID.String()),
		RefreshHash:     row.RefreshHash,
		PrevRefreshHash: prev,
		ExpiresAt:       row.ExpiresAt,
		Revoked:         row.RevokedAt.Valid,
	}
}
