// Package app holds identity use cases and the ports they need.
package app

import (
	"context"
	"errors"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
)

// TokenIssuer signs an access JWT. adapters/tokensigner implements it.
type TokenIssuer interface {
	Issue(userID domain.UserID) (token string, expiresIn int, err error)
	IssueSession(userID domain.UserID, sessionID domain.SessionID) (token string, expiresIn int, err error)
}

// Clock supplies the current time so expiry tests do not sleep.
type Clock interface {
	Now() time.Time
}

// SMSSender delivers a one-time code. Log is the local stand-in; live is SMS.ru.
type SMSSender interface {
	Send(ctx context.Context, phone domain.Phone, code string) error
}

// CodeHasher hashes and compares OTPs. adapters/secrets implements it.
type CodeHasher interface {
	Hash(phone domain.Phone, code string) string
	Equal(phone domain.Phone, code, hash string) bool
}

// CodeGenerator draws a numeric OTP.
type CodeGenerator interface {
	SignInCode() (string, error)
}

// RefreshGenerator draws an opaque refresh token and its storage hash.
type RefreshGenerator interface {
	RefreshToken() (plain, hash string, err error)
	HashRefresh(plain string) string
}

// SignInRecord is the stored challenge for one phone.
type SignInRecord struct {
	Phone           domain.Phone
	CodeHash        string
	ExpiresAt       time.Time
	Attempts        int
	SentAt          time.Time
	Consumed        bool
	SendCount       int
	WindowStartedAt time.Time
}

// UserRecord is a stored user.
type UserRecord struct {
	ID    domain.UserID
	Phone domain.Phone
}

// SessionRecord is a stored login session. Refresh plaintext is never stored.
type SessionRecord struct {
	ID              domain.SessionID
	UserID          domain.UserID
	RefreshHash     string
	PrevRefreshHash string
	ExpiresAt       time.Time
	Revoked         bool
}

// LoginStore persists users, codes, sessions, and devices.
type LoginStore interface {
	GetSignInCode(ctx context.Context, phone domain.Phone) (SignInRecord, error)
	GetSignInCodeForUpdate(ctx context.Context, phone domain.Phone) (SignInRecord, error)
	SaveSignInCode(ctx context.Context, rec SignInRecord) error
	IncrementSignInAttempts(ctx context.Context, phone domain.Phone) (int, error)
	ConsumeSignInCode(ctx context.Context, phone domain.Phone, at time.Time) error

	GetUserByPhone(ctx context.Context, phone domain.Phone) (UserRecord, error)
	GetUserByID(ctx context.Context, id domain.UserID) (UserRecord, error)
	InsertUser(ctx context.Context, phone domain.Phone) (UserRecord, error)

	InsertSession(ctx context.Context, userID domain.UserID, refreshHash string, expiresAt time.Time) (SessionRecord, error)
	GetSessionByRefreshHash(ctx context.Context, hash string) (SessionRecord, error)
	GetSessionByRefreshHashForUpdate(ctx context.Context, hash string) (SessionRecord, error)
	GetSessionByPrevRefreshHash(ctx context.Context, hash string) (SessionRecord, error)
	GetSessionByID(ctx context.Context, id domain.SessionID) (SessionRecord, error)
	RotateSessionRefresh(ctx context.Context, id domain.SessionID, newHash, expectedHash string, expiresAt time.Time) error
	RevokeSession(ctx context.Context, id domain.SessionID, userID domain.UserID, at time.Time) error

	UpsertDevice(ctx context.Context, userID domain.UserID, platform domain.Platform, pushToken, timezone string, at time.Time) error
	GetDevice(ctx context.Context, userID domain.UserID, platform domain.Platform) (DeviceRecord, error)
	ListUserDevices(ctx context.Context, userID domain.UserID) ([]DeviceRecord, error)
}

// DeviceRecord is a stored push token and the device calendar zone.
type DeviceRecord struct {
	UserID    domain.UserID
	Platform  domain.Platform
	PushToken string
	Timezone  string
	UpdatedAt time.Time
}

// TxManager runs fn in one database transaction.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(context.Context) error) error
}

// ErrNotFound is returned by LoginStore when a row is missing.
var ErrNotFound = errors.New("not found")
