package app_test

import (
	"context"
	"sync"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
)

type memStore struct {
	mu       sync.Mutex
	plans    map[domain.UserID]domain.Plan
	receipts map[string]domain.UserID
}

func newMemStore() *memStore {
	return &memStore{
		plans:    make(map[domain.UserID]domain.Plan),
		receipts: make(map[string]domain.UserID),
	}
}

func (s *memStore) GetPlan(_ context.Context, userID domain.UserID) (domain.Plan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	plan, ok := s.plans[userID]
	if !ok {
		return "", app.ErrNotFound
	}
	return plan, nil
}

func (s *memStore) GrantPremium(_ context.Context, userID domain.UserID, store domain.Store, receipt string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := string(store) + "\x00" + receipt
	if _, used := s.receipts[key]; used {
		return domain.ErrReceiptUsed
	}
	s.receipts[key] = userID
	s.plans[userID] = domain.PlanPremium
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
