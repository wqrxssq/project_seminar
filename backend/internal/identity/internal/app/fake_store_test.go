package app_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"sync"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
)

type fakeStore struct {
	mu       sync.Mutex
	codes    map[domain.Phone]app.SignInRecord
	users    map[domain.Phone]app.UserRecord
	usersID  map[domain.UserID]app.UserRecord
	sessions map[domain.SessionID]app.SessionRecord
	byHash   map[string]domain.SessionID
	byPrev   map[string]domain.SessionID
	devices  map[string]app.DeviceRecord
	nextUser int
	nextSess int
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		codes:    map[domain.Phone]app.SignInRecord{},
		users:    map[domain.Phone]app.UserRecord{},
		usersID:  map[domain.UserID]app.UserRecord{},
		sessions: map[domain.SessionID]app.SessionRecord{},
		byHash:   map[string]domain.SessionID{},
		byPrev:   map[string]domain.SessionID{},
		devices:  map[string]app.DeviceRecord{},
	}
}

func (s *fakeStore) GetSignInCode(_ context.Context, phone domain.Phone) (app.SignInRecord, error) {
	return s.signInCode(phone)
}

func (s *fakeStore) GetSignInCodeForUpdate(_ context.Context, phone domain.Phone) (app.SignInRecord, error) {
	return s.signInCode(phone)
}

func (s *fakeStore) signInCode(phone domain.Phone) (app.SignInRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.codes[phone]
	if !ok {
		return app.SignInRecord{}, app.ErrNotFound
	}
	return rec, nil
}

func (s *fakeStore) SaveSignInCode(_ context.Context, rec app.SignInRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.codes[rec.Phone] = rec
	return nil
}

func (s *fakeStore) IncrementSignInAttempts(_ context.Context, phone domain.Phone) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.codes[phone]
	if !ok {
		return 0, app.ErrNotFound
	}
	if rec.Attempts >= domain.SignInMaxAttempts {
		return rec.Attempts, app.ErrNotFound
	}
	rec.Attempts++
	s.codes[phone] = rec
	return rec.Attempts, nil
}

func (s *fakeStore) ConsumeSignInCode(_ context.Context, phone domain.Phone, _ time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.codes[phone]
	if !ok || rec.Consumed {
		return app.ErrNotFound
	}
	rec.Consumed = true
	s.codes[phone] = rec
	return nil
}

func (s *fakeStore) GetUserByPhone(_ context.Context, phone domain.Phone) (app.UserRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[phone]
	if !ok {
		return app.UserRecord{}, app.ErrNotFound
	}
	return u, nil
}

func (s *fakeStore) GetUserByID(_ context.Context, id domain.UserID) (app.UserRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.usersID[id]
	if !ok {
		return app.UserRecord{}, app.ErrNotFound
	}
	return u, nil
}

func (s *fakeStore) InsertUser(_ context.Context, phone domain.Phone) (app.UserRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[phone]; ok {
		return app.UserRecord{}, errors.New("duplicate phone")
	}
	s.nextUser++
	id := domain.UserID(fmt.Sprintf("11111111-1111-4111-8111-%012d", s.nextUser))
	u := app.UserRecord{ID: id, Phone: phone}
	s.users[phone] = u
	s.usersID[id] = u
	return u, nil
}

func (s *fakeStore) InsertSession(_ context.Context, userID domain.UserID, refreshHash string, expiresAt time.Time) (app.SessionRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextSess++
	id := domain.SessionID(fmt.Sprintf("22222222-2222-4222-8222-%012d", s.nextSess))
	rec := app.SessionRecord{ID: id, UserID: userID, RefreshHash: refreshHash, ExpiresAt: expiresAt}
	s.sessions[id] = rec
	s.byHash[refreshHash] = id
	return rec, nil
}

func (s *fakeStore) GetSessionByRefreshHash(_ context.Context, hash string) (app.SessionRecord, error) {
	return s.sessionByRefreshHash(hash)
}

func (s *fakeStore) GetSessionByRefreshHashForUpdate(_ context.Context, hash string) (app.SessionRecord, error) {
	return s.sessionByRefreshHash(hash)
}

func (s *fakeStore) sessionByRefreshHash(hash string) (app.SessionRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id, ok := s.byHash[hash]
	if !ok {
		return app.SessionRecord{}, app.ErrNotFound
	}
	return s.sessions[id], nil
}

func (s *fakeStore) GetSessionByPrevRefreshHash(_ context.Context, hash string) (app.SessionRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id, ok := s.byPrev[hash]
	if !ok {
		return app.SessionRecord{}, app.ErrNotFound
	}
	return s.sessions[id], nil
}

func (s *fakeStore) GetSessionByID(_ context.Context, id domain.SessionID) (app.SessionRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.sessions[id]
	if !ok {
		return app.SessionRecord{}, app.ErrNotFound
	}
	return rec, nil
}

func (s *fakeStore) RotateSessionRefresh(_ context.Context, id domain.SessionID, newHash, expectedHash string, expiresAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.sessions[id]
	if !ok || rec.Revoked || rec.RefreshHash != expectedHash {
		return app.ErrNotFound
	}
	delete(s.byHash, rec.RefreshHash)
	if rec.PrevRefreshHash != "" {
		delete(s.byPrev, rec.PrevRefreshHash)
	}
	rec.PrevRefreshHash = rec.RefreshHash
	rec.RefreshHash = newHash
	rec.ExpiresAt = expiresAt
	s.sessions[id] = rec
	s.byHash[newHash] = id
	s.byPrev[rec.PrevRefreshHash] = id
	return nil
}

func (s *fakeStore) RevokeSession(_ context.Context, id domain.SessionID, userID domain.UserID, _ time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.sessions[id]
	if !ok || rec.UserID != userID {
		return app.ErrNotFound
	}
	rec.Revoked = true
	s.sessions[id] = rec
	return nil
}

func (s *fakeStore) UpsertDevice(_ context.Context, userID domain.UserID, platform domain.Platform, pushToken, timezone string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.devices[string(userID)+"/"+string(platform)] = app.DeviceRecord{
		UserID: userID, Platform: platform, PushToken: pushToken, Timezone: timezone, UpdatedAt: at,
	}
	return nil
}

func (s *fakeStore) GetDevice(_ context.Context, userID domain.UserID, platform domain.Platform) (app.DeviceRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	got, ok := s.devices[string(userID)+"/"+string(platform)]
	if !ok {
		return app.DeviceRecord{}, app.ErrNotFound
	}
	return got, nil
}

func (s *fakeStore) ListUserDevices(_ context.Context, userID domain.UserID) ([]app.DeviceRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]app.DeviceRecord, 0)
	for _, rec := range s.devices {
		if rec.UserID == userID {
			out = append(out, rec)
		}
	}
	return out, nil
}

func (s *fakeStore) clone() *fakeStore {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := newFakeStore()
	out.nextUser = s.nextUser
	out.nextSess = s.nextSess
	maps.Copy(out.codes, s.codes)
	maps.Copy(out.users, s.users)
	maps.Copy(out.usersID, s.usersID)
	maps.Copy(out.sessions, s.sessions)
	maps.Copy(out.byHash, s.byHash)
	maps.Copy(out.byPrev, s.byPrev)
	maps.Copy(out.devices, s.devices)
	return out
}

func (s *fakeStore) restore(from *fakeStore) {
	copied := from.clone()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.codes = copied.codes
	s.users = copied.users
	s.usersID = copied.usersID
	s.sessions = copied.sessions
	s.byHash = copied.byHash
	s.byPrev = copied.byPrev
	s.devices = copied.devices
	s.nextUser = copied.nextUser
	s.nextSess = copied.nextSess
}

// rollbackTx matches postgres.TxManager: an error from fn discards writes.
type rollbackTx struct {
	store *fakeStore
}

func (t rollbackTx) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	snap := t.store.clone()
	if err := fn(ctx); err != nil {
		t.store.restore(snap)
		return err
	}
	return nil
}
