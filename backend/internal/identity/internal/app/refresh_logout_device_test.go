package app_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
)

func TestRefreshRotatesAndRejectsReuse(t *testing.T) {
	t.Parallel()
	now := time.Unix(1_700_000_000, 0).UTC()
	store := newFakeStore()
	require.NoError(t, store.SaveSignInCode(t.Context(), app.SignInRecord{
		Phone:     "+79991234567",
		CodeHash:  fakeHasher{}.Hash("+79991234567", "123456"),
		ExpiresAt: now.Add(domain.SignInCodeTTL),
		SentAt:    now,
	}))
	refresh := &seqRefresh{}
	create := app.NewCreateSession(store, nopTx{}, fakeHasher{}, refresh, stubSessionIssuer{}, frozenClock{now: now})
	created, err := create.Handle(t.Context(), "+79991234567", "123456")
	require.NoError(t, err)
	assert.Equal(t, "refresh-1", created.RefreshToken)

	uc := app.NewRefreshSession(store, nopTx{}, refresh, stubSessionIssuer{}, frozenClock{now: now})
	got, err := uc.Handle(t.Context(), created.RefreshToken)
	require.NoError(t, err)
	assert.Equal(t, "refresh-2", got.RefreshToken)

	_, err = uc.Handle(t.Context(), created.RefreshToken)
	require.ErrorIs(t, err, domain.ErrRefreshRejected)

	_, err = uc.Handle(t.Context(), got.RefreshToken)
	require.ErrorIs(t, err, domain.ErrRefreshRejected)
}

func TestRefreshReuseRevokesWhenTxRollsBackOnError(t *testing.T) {
	t.Parallel()
	now := time.Unix(1_700_000_000, 0).UTC()
	store := newFakeStore()
	require.NoError(t, store.SaveSignInCode(t.Context(), app.SignInRecord{
		Phone:     "+79991234567",
		CodeHash:  fakeHasher{}.Hash("+79991234567", "123456"),
		ExpiresAt: now.Add(domain.SignInCodeTTL),
		SentAt:    now,
	}))
	refresh := &seqRefresh{}
	tx := rollbackTx{store: store}
	create := app.NewCreateSession(store, tx, fakeHasher{}, refresh, stubSessionIssuer{}, frozenClock{now: now})
	created, err := create.Handle(t.Context(), "+79991234567", "123456")
	require.NoError(t, err)

	uc := app.NewRefreshSession(store, tx, refresh, stubSessionIssuer{}, frozenClock{now: now})
	got, err := uc.Handle(t.Context(), created.RefreshToken)
	require.NoError(t, err)

	_, err = uc.Handle(t.Context(), created.RefreshToken)
	require.ErrorIs(t, err, domain.ErrRefreshRejected)

	_, err = uc.Handle(t.Context(), got.RefreshToken)
	require.ErrorIs(t, err, domain.ErrRefreshRejected)
}

func TestRefreshLostRotateIsRejected(t *testing.T) {
	t.Parallel()
	store, created := loginOnce(t)
	uc := app.NewRefreshSession(lostRotateStore{store}, nopTx{}, fakeRefresh{}, stubSessionIssuer{}, frozenClock{now: time.Unix(1_700_000_000, 0).UTC()})

	_, err := uc.Handle(t.Context(), created.RefreshToken)
	require.ErrorIs(t, err, domain.ErrRefreshRejected)
}

func TestRefreshRejectsUnknownToken(t *testing.T) {
	t.Parallel()
	uc := app.NewRefreshSession(newFakeStore(), nopTx{}, fakeRefresh{}, stubSessionIssuer{}, frozenClock{now: time.Now().UTC()})
	_, err := uc.Handle(t.Context(), "missing")
	require.ErrorIs(t, err, domain.ErrRefreshRejected)
}

func TestLogoutRevokesOnlyCurrentSession(t *testing.T) {
	t.Parallel()
	store, created := loginOnce(t)
	user, err := store.GetUserByPhone(t.Context(), "+79991234567")
	require.NoError(t, err)
	session, err := store.GetSessionByRefreshHash(t.Context(), fakeRefresh{}.HashRefresh(created.RefreshToken))
	require.NoError(t, err)

	revoke := app.NewRevokeSession(store, frozenClock{now: time.Now().UTC()})
	require.NoError(t, revoke.Handle(t.Context(), string(user.ID), string(session.ID)))

	refresh := app.NewRefreshSession(store, nopTx{}, fakeRefresh{}, stubSessionIssuer{}, frozenClock{now: time.Unix(1_700_000_000, 0).UTC()})
	_, err = refresh.Handle(t.Context(), created.RefreshToken)
	require.ErrorIs(t, err, domain.ErrRefreshRejected)
}

func TestPutDeviceUpsertsToken(t *testing.T) {
	t.Parallel()
	store, _ := loginOnce(t)
	user, err := store.GetUserByPhone(t.Context(), "+79991234567")
	require.NoError(t, err)

	uc := app.NewPutDevice(store, frozenClock{now: time.Now().UTC()})
	require.NoError(t, uc.Handle(t.Context(), string(user.ID), "ios", "push-1", ""))
	require.NoError(t, uc.Handle(t.Context(), string(user.ID), "ios", "push-2", "Europe/Moscow"))
	got := store.devices[string(user.ID)+"/ios"]
	assert.Equal(t, "push-2", got.PushToken)
	assert.Equal(t, "Europe/Moscow", got.Timezone)

	require.NoError(t, uc.Handle(t.Context(), string(user.ID), "ios", "push-3", ""))
	kept := store.devices[string(user.ID)+"/ios"]
	assert.Equal(t, "push-3", kept.PushToken)
	assert.Equal(t, "Europe/Moscow", kept.Timezone)
}

func TestPutDeviceRejectsUnknownUser(t *testing.T) {
	t.Parallel()
	uc := app.NewPutDevice(newFakeStore(), frozenClock{now: time.Now().UTC()})
	err := uc.Handle(t.Context(), "11111111-1111-4111-8111-111111111111", "ios", "push", "")
	require.ErrorIs(t, err, app.ErrUserNotFound)
}

func TestPutDeviceRejectsBadTimezone(t *testing.T) {
	t.Parallel()
	store, _ := loginOnce(t)
	user, err := store.GetUserByPhone(t.Context(), "+79991234567")
	require.NoError(t, err)
	uc := app.NewPutDevice(store, frozenClock{now: time.Now().UTC()})
	err = uc.Handle(t.Context(), string(user.ID), "ios", "push", "Not/AZone")
	require.ErrorIs(t, err, domain.ErrInvalidTimezone)
}

func TestListUserDevicesReturnsStoredTokens(t *testing.T) {
	t.Parallel()
	store, _ := loginOnce(t)
	user, err := store.GetUserByPhone(t.Context(), "+79991234567")
	require.NoError(t, err)
	put := app.NewPutDevice(store, frozenClock{now: time.Now().UTC()})
	require.NoError(t, put.Handle(t.Context(), string(user.ID), "android", "fcm-1", "UTC"))

	got, err := app.NewListUserDevices(store).Handle(t.Context(), string(user.ID))
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "fcm-1", got[0].PushToken)
	assert.Equal(t, domain.PlatformAndroid, got[0].Platform)
}

func loginOnce(t *testing.T) (*fakeStore, app.SessionTokens) {
	t.Helper()
	store, create := primedLogin(t, "123456")
	got, err := create.Handle(t.Context(), "+79991234567", "123456")
	require.NoError(t, err)
	return store, got
}

type seqRefresh struct{ n int }

func (s *seqRefresh) RefreshToken() (string, string, error) {
	s.n++
	plain := fmt.Sprintf("refresh-%d", s.n)
	return plain, s.HashRefresh(plain), nil
}

func (s *seqRefresh) HashRefresh(plain string) string { return "hash:" + plain }

type lostRotateStore struct{ *fakeStore }

func (lostRotateStore) RotateSessionRefresh(context.Context, domain.SessionID, string, string, time.Time) error {
	return app.ErrNotFound
}
