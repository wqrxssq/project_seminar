package app_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
)

func TestCreateSessionIssuesTokensAndCreatesUser(t *testing.T) {
	t.Parallel()
	store, uc := primedLogin(t, "123456")

	got, err := uc.Handle(t.Context(), "+79991234567", "123456")
	require.NoError(t, err)
	assert.Equal(t, "access", got.AccessToken)
	assert.Equal(t, "refresh-plain", got.RefreshToken)
	assert.Equal(t, 900, got.ExpiresIn)

	user, err := store.GetUserByPhone(t.Context(), "+79991234567")
	require.NoError(t, err)
	assert.Equal(t, domain.Phone("+79991234567"), user.Phone)

	rec, err := store.GetSignInCode(t.Context(), "+79991234567")
	require.NoError(t, err)
	assert.True(t, rec.Consumed)
}

func TestCreateSessionRejectsWrongExpiredAndReusedCodes(t *testing.T) {
	t.Parallel()
	now := time.Unix(1_700_000_000, 0).UTC()
	store := newFakeStore()
	clock := &mutableClock{now: now}
	require.NoError(t, store.SaveSignInCode(t.Context(), app.SignInRecord{
		Phone:     "+79991234567",
		CodeHash:  fakeHasher{}.Hash("+79991234567", "123456"),
		ExpiresAt: now.Add(domain.SignInCodeTTL),
		SentAt:    now,
	}))
	uc := app.NewCreateSession(store, nopTx{}, fakeHasher{}, fakeRefresh{}, stubSessionIssuer{}, clock)

	_, err := uc.Handle(t.Context(), "+79991234567", "000000")
	require.ErrorIs(t, err, domain.ErrSignInRejected)

	clock.now = now.Add(domain.SignInCodeTTL + time.Second)
	_, err = uc.Handle(t.Context(), "+79991234567", "123456")
	require.ErrorIs(t, err, domain.ErrSignInRejected)

	clock.now = now
	got, err := uc.Handle(t.Context(), "+79991234567", "123456")
	require.NoError(t, err)
	assert.NotEmpty(t, got.AccessToken)

	_, err = uc.Handle(t.Context(), "+79991234567", "123456")
	require.ErrorIs(t, err, domain.ErrSignInRejected)
}

func TestCreateSessionLocksAfterMaxAttempts(t *testing.T) {
	t.Parallel()
	store, uc := primedLogin(t, "123456")
	for range domain.SignInMaxAttempts {
		_, err := uc.Handle(t.Context(), "+79991234567", "000000")
		require.ErrorIs(t, err, domain.ErrSignInRejected)
	}
	_, err := uc.Handle(t.Context(), "+79991234567", "123456")
	require.ErrorIs(t, err, domain.ErrSignInRejected)
	_ = store
}

func TestCreateSessionKeepsFailedAttemptsWhenTxRollsBackOnError(t *testing.T) {
	t.Parallel()
	now := time.Unix(1_700_000_000, 0).UTC()
	store := newFakeStore()
	require.NoError(t, store.SaveSignInCode(t.Context(), app.SignInRecord{
		Phone:     "+79991234567",
		CodeHash:  fakeHasher{}.Hash("+79991234567", "123456"),
		ExpiresAt: now.Add(domain.SignInCodeTTL),
		SentAt:    now,
	}))
	uc := app.NewCreateSession(store, rollbackTx{store: store}, fakeHasher{}, fakeRefresh{}, stubSessionIssuer{}, frozenClock{now: now})
	for range domain.SignInMaxAttempts {
		_, err := uc.Handle(t.Context(), "+79991234567", "000000")
		require.ErrorIs(t, err, domain.ErrSignInRejected)
	}
	rec, err := store.GetSignInCode(t.Context(), "+79991234567")
	require.NoError(t, err)
	assert.Equal(t, domain.SignInMaxAttempts, rec.Attempts)
	assert.True(t, rec.Consumed)

	_, err = uc.Handle(t.Context(), "+79991234567", "123456")
	require.ErrorIs(t, err, domain.ErrSignInRejected)
}

func TestCreateSessionRejectsLostConsume(t *testing.T) {
	t.Parallel()
	store, _ := primedLogin(t, "123456")
	uc := app.NewCreateSession(lostConsumeStore{store}, nopTx{}, fakeHasher{}, fakeRefresh{}, stubSessionIssuer{}, frozenClock{now: time.Unix(1_700_000_000, 0).UTC()})

	_, err := uc.Handle(t.Context(), "+79991234567", "123456")
	require.ErrorIs(t, err, domain.ErrSignInRejected)
	assert.Empty(t, store.sessions)
}

func TestCreateSessionRejectsInvalidPhone(t *testing.T) {
	t.Parallel()
	_, uc := primedLogin(t, "123456")
	_, err := uc.Handle(t.Context(), "8999", "123456")
	require.ErrorIs(t, err, domain.ErrInvalidPhone)
}

func primedLogin(t *testing.T, code string) (*fakeStore, *app.CreateSession) {
	t.Helper()
	now := time.Unix(1_700_000_000, 0).UTC()
	store := newFakeStore()
	require.NoError(t, store.SaveSignInCode(t.Context(), app.SignInRecord{
		Phone:     "+79991234567",
		CodeHash:  fakeHasher{}.Hash("+79991234567", code),
		ExpiresAt: now.Add(domain.SignInCodeTTL),
		SentAt:    now,
	}))
	uc := app.NewCreateSession(store, nopTx{}, fakeHasher{}, fakeRefresh{}, stubSessionIssuer{}, frozenClock{now: now})
	return store, uc
}

type nopTx struct{}

func (nopTx) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type fakeRefresh struct{}

func (fakeRefresh) RefreshToken() (string, string, error) {
	return "refresh-plain", fakeRefresh{}.HashRefresh("refresh-plain"), nil
}

func (fakeRefresh) HashRefresh(plain string) string { return "hash:" + plain }

type stubSessionIssuer struct{}

func (stubSessionIssuer) Issue(domain.UserID) (string, int, error) { return "stub", 900, nil }

func (stubSessionIssuer) IssueSession(domain.UserID, domain.SessionID) (string, int, error) {
	return "access", 900, nil
}

type lostConsumeStore struct{ *fakeStore }

func (lostConsumeStore) ConsumeSignInCode(context.Context, domain.Phone, time.Time) error {
	return app.ErrNotFound
}
