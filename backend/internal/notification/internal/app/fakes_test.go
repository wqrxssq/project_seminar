package app_test

import (
	"context"
	"sync"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/domain"
)

type memStore struct {
	mu    sync.Mutex
	prefs map[domain.UserID]domain.Preferences
	deliv map[string]domain.Delivery
}

func newMemStore() *memStore {
	return &memStore{
		prefs: map[domain.UserID]domain.Preferences{},
		deliv: map[string]domain.Delivery{},
	}
}

func deliveryKey(d domain.Delivery) string {
	return string(d.UserID) + "/" + string(d.TaskID) + "/" + string(d.LocalDueDay) + "/" + string(d.Type)
}

func (s *memStore) GetPreferences(_ context.Context, userID domain.UserID) (domain.Preferences, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	got, ok := s.prefs[userID]
	if !ok {
		return domain.Preferences{}, app.ErrNotFound
	}
	return got, nil
}

func (s *memStore) UpsertPreferences(_ context.Context, userID domain.UserID, prefs domain.Preferences) (domain.Preferences, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.prefs[userID] = prefs
	return prefs, nil
}

func (s *memStore) InsertDelivery(_ context.Context, delivery domain.Delivery) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := deliveryKey(delivery)
	if _, ok := s.deliv[key]; ok {
		return false, nil
	}
	s.deliv[key] = delivery
	return true, nil
}

func (s *memStore) DeleteDelivery(_ context.Context, delivery domain.Delivery) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.deliv, deliveryKey(delivery))
	return nil
}

func (s *memStore) ListDeliveries(_ context.Context) ([]domain.Delivery, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]domain.Delivery, 0, len(s.deliv))
	for key := range s.deliv {
		out = append(out, s.deliv[key])
	}
	return out, nil
}

type stubDevices struct {
	rows map[domain.UserID][]domain.Device
}

func (s stubDevices) ListUserDevices(_ context.Context, userID domain.UserID) ([]domain.Device, error) {
	return s.rows[userID], nil
}

type recordingSender struct {
	mu   sync.Mutex
	sent []app.Push
	fail error
}

func (s *recordingSender) Send(_ context.Context, push app.Push) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fail != nil {
		return s.fail
	}
	s.sent = append(s.sent, push)
	return nil
}

type frozenClock struct{ now time.Time }

func (c frozenClock) Now() time.Time { return c.now }

type passthroughTx struct{}

func (passthroughTx) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}
