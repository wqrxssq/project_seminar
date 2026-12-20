package app_test

import (
	"context"
	"sync"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

type immediateTx struct{}

func (immediateTx) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type fixedIDs struct{ id domain.ApartmentID }

func (f fixedIDs) NewApartmentID() domain.ApartmentID { return f.id }

type allowAll struct{ limit int }

func (a allowAll) ApartmentLimit(context.Context, domain.UserID) (int, error) {
	return a.limit, nil
}

type memStore struct {
	mu   sync.Mutex
	rows map[domain.ApartmentID]domain.Apartment
}

func newMemStore() *memStore {
	return &memStore{rows: make(map[domain.ApartmentID]domain.Apartment)}
}

func (s *memStore) Insert(_ context.Context, apt domain.Apartment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rows[apt.ID] = apt
	return nil
}

func (s *memStore) Get(_ context.Context, id domain.ApartmentID) (domain.Apartment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	apt, ok := s.rows[id]
	if !ok {
		return domain.Apartment{}, app.ErrNotFound
	}
	return apt, nil
}

func (s *memStore) Activate(_ context.Context, id domain.ApartmentID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	apt, ok := s.rows[id]
	if !ok {
		return app.ErrNotFound
	}
	apt.Status = domain.StatusActive
	s.rows[id] = apt
	return nil
}

func (s *memStore) DeleteProvisioning(_ context.Context, id domain.ApartmentID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	apt, ok := s.rows[id]
	if ok && apt.Status == domain.StatusProvisioning {
		delete(s.rows, id)
	}
	return nil
}

func (s *memStore) ListActiveByIDs(_ context.Context, ids []domain.ApartmentID) ([]domain.Apartment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []domain.Apartment
	for _, id := range ids {
		apt, ok := s.rows[id]
		if ok && apt.Status == domain.StatusActive {
			out = append(out, apt)
		}
	}
	return out, nil
}

type fakeMembership struct {
	mu      sync.Mutex
	byUser  map[domain.UserID][]app.UserApartment
	members map[domain.ApartmentID][]domain.Member
	claim   error
	authErr error
}

func newFakeMembership() *fakeMembership {
	return &fakeMembership{
		byUser:  make(map[domain.UserID][]app.UserApartment),
		members: make(map[domain.ApartmentID][]domain.Member),
	}
}

func (m *fakeMembership) ClaimOwner(_ context.Context, apartmentID domain.ApartmentID, userID domain.UserID, role domain.Role, _ int) error {
	if m.claim != nil {
		return m.claim
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.byUser[userID] = append(m.byUser[userID], app.UserApartment{ApartmentID: apartmentID, Role: role})
	m.members[apartmentID] = []domain.Member{{UserID: userID, Role: role, Owner: true}}
	return nil
}

func (m *fakeMembership) Authorize(_ context.Context, apartmentID domain.ApartmentID, userID domain.UserID) (domain.Role, error) {
	if m.authErr != nil {
		return "", m.authErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, member := range m.members[apartmentID] {
		if member.UserID == userID {
			return member.Role, nil
		}
	}
	return "", domain.ErrNotMember
}

func (m *fakeMembership) ListUserApartments(_ context.Context, userID domain.UserID) ([]app.UserApartment, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]app.UserApartment(nil), m.byUser[userID]...), nil
}

func (m *fakeMembership) ListMembers(_ context.Context, apartmentID domain.ApartmentID) ([]domain.Member, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]domain.Member(nil), m.members[apartmentID]...), nil
}
