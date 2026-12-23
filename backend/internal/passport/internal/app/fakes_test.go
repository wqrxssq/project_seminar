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

type seqIDs struct {
	ids []domain.ApartmentID
	n   int
}

func (s *seqIDs) NewApartmentID() domain.ApartmentID {
	id := s.ids[s.n]
	s.n++
	return id
}

type allowAll struct{ limit int }

func (a allowAll) ApartmentLimit(context.Context, domain.UserID) (int, error) {
	return a.limit, nil
}

type memStore struct {
	mu          sync.Mutex
	rows        map[domain.ApartmentID]domain.Apartment
	activateErr error
}

func newMemStore() *memStore {
	return &memStore{rows: make(map[domain.ApartmentID]domain.Apartment)}
}

func (s *memStore) Insert(ctx context.Context, apt domain.Apartment) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rows[apt.ID] = apt
	return nil
}

func (s *memStore) Get(ctx context.Context, id domain.ApartmentID) (domain.Apartment, error) {
	if err := ctx.Err(); err != nil {
		return domain.Apartment{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	apt, ok := s.rows[id]
	if !ok {
		return domain.Apartment{}, app.ErrNotFound
	}
	return apt, nil
}

func (s *memStore) Activate(ctx context.Context, id domain.ApartmentID) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.activateErr != nil {
		return s.activateErr
	}
	apt, ok := s.rows[id]
	if !ok {
		return app.ErrNotFound
	}
	apt.Status = domain.StatusActive
	s.rows[id] = apt
	return nil
}

func (s *memStore) DeleteProvisioning(ctx context.Context, id domain.ApartmentID) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	apt, ok := s.rows[id]
	if ok && apt.Status == domain.StatusProvisioning {
		delete(s.rows, id)
	}
	return nil
}

func (s *memStore) ListActiveByIDs(ctx context.Context, ids []domain.ApartmentID) ([]domain.Apartment, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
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
	mu              sync.Mutex
	byUser          map[domain.UserID][]app.UserApartment
	members         map[domain.ApartmentID][]domain.Member
	claim           error
	claimAfterWrite error
	claimHook       func()
	authErr         error
}

func newFakeMembership() *fakeMembership {
	return &fakeMembership{
		byUser:  make(map[domain.UserID][]app.UserApartment),
		members: make(map[domain.ApartmentID][]domain.Member),
	}
}

func (m *fakeMembership) ClaimOwner(ctx context.Context, apartmentID domain.ApartmentID, userID domain.UserID, role domain.Role, _ int) error {
	if m.claimHook != nil {
		m.claimHook()
	}
	if m.claim != nil {
		return m.claim
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.byUser[userID] = append(m.byUser[userID], app.UserApartment{ApartmentID: apartmentID, Role: role})
	m.members[apartmentID] = []domain.Member{{UserID: userID, Role: role, Owner: true}}
	if m.claimAfterWrite != nil {
		return m.claimAfterWrite
	}
	return nil
}

func (m *fakeMembership) Authorize(ctx context.Context, apartmentID domain.ApartmentID, userID domain.UserID) (domain.Role, error) {
	if m.authErr != nil {
		return "", m.authErr
	}
	if err := ctx.Err(); err != nil {
		return "", err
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

func (m *fakeMembership) ListUserApartments(ctx context.Context, userID domain.UserID) ([]app.UserApartment, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]app.UserApartment(nil), m.byUser[userID]...), nil
}

func (m *fakeMembership) ListMembers(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Member, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]domain.Member(nil), m.members[apartmentID]...), nil
}
