package app_test

import (
	"context"
	"sync"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
)

type memStore struct {
	mu            sync.Mutex
	records       map[domain.UserID]domain.Record
	receipts      map[string]domain.UserID
	notifications map[string]struct{}
}

func newMemStore() *memStore {
	return &memStore{
		records:       make(map[domain.UserID]domain.Record),
		receipts:      make(map[string]domain.UserID),
		notifications: make(map[string]struct{}),
	}
}

func (s *memStore) GetRecord(_ context.Context, userID domain.UserID) (domain.Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.records[userID]
	if !ok {
		return domain.Record{}, app.ErrNotFound
	}
	return rec, nil
}

func (s *memStore) GrantPremium(_ context.Context, userID domain.UserID, store domain.Store, receipt string, expiresAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := string(store) + "\x00" + receipt
	if _, used := s.receipts[key]; used {
		return domain.ErrReceiptUsed
	}
	s.receipts[key] = userID
	s.records[userID] = domain.Record{Plan: domain.PlanPremium, ExpiresAt: expiresAt}
	return nil
}

func (s *memStore) SetPremiumUntil(_ context.Context, userID domain.UserID, expiresAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records[userID] = domain.Record{Plan: domain.PlanPremium, ExpiresAt: expiresAt}
	return nil
}

func (s *memStore) RevokePremium(_ context.Context, userID domain.UserID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records[userID] = domain.Record{Plan: domain.PlanBase}
	return nil
}

func (s *memStore) UserByReceipt(_ context.Context, store domain.Store, receipt string) (domain.UserID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	userID, ok := s.receipts[string(store)+"\x00"+receipt]
	if !ok {
		return "", app.ErrNotFound
	}
	return userID, nil
}

func (s *memStore) RememberNotification(_ context.Context, store domain.Store, notificationID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := string(store) + "\x00" + notificationID
	if _, seen := s.notifications[key]; seen {
		return app.ErrNotificationSeen
	}
	s.notifications[key] = struct{}{}
	return nil
}

func (s *memStore) ExpirePremium(_ context.Context, userID domain.UserID, expiresAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.records[userID]
	if !ok || rec.Plan != domain.PlanPremium {
		return app.ErrNotFound
	}
	rec.ExpiresAt = expiresAt
	s.records[userID] = rec
	return nil
}

type immediateTx struct{}

func (immediateTx) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type fakeVerifier struct {
	accept bool
	err    error
	calls  int
}

func (v *fakeVerifier) Verify(context.Context, domain.Store, string) (bool, error) {
	v.calls++
	return v.accept, v.err
}

type fakeMembership struct {
	occupancy map[domain.UserID][]domain.Occupancy
	members   map[domain.ApartmentID][]domain.Member
	listErr   error
}

func (m fakeMembership) ListUserApartments(_ context.Context, userID domain.UserID) ([]domain.Occupancy, error) {
	if m.listErr != nil {
		return nil, m.listErr
	}
	return m.occupancy[userID], nil
}

func (m fakeMembership) ListMembers(_ context.Context, apartmentID domain.ApartmentID) ([]domain.Member, error) {
	if m.listErr != nil {
		return nil, m.listErr
	}
	return m.members[apartmentID], nil
}

type frozenClock struct {
	now time.Time
}

func (c frozenClock) Now() time.Time { return c.now }

type stubParser struct {
	note domain.Notification
	err  error
}

func (p stubParser) Parse(context.Context, domain.Store, []byte, app.NotifyAuth) (domain.Notification, error) {
	return p.note, p.err
}
