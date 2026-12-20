package app_test

import (
	"context"
	"sync"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

type immediateTx struct{}

func (immediateTx) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type fakeStore struct {
	mu    sync.Mutex
	rows  map[string]domain.Membership
	sides map[string]domain.Side
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		rows:  make(map[string]domain.Membership),
		sides: make(map[string]domain.Side),
	}
}

func memberKey(apartmentID domain.ApartmentID, userID domain.UserID) string {
	return string(apartmentID) + "/" + string(userID)
}

func sideKey(apartmentID domain.ApartmentID, side domain.Side) string {
	return string(apartmentID) + "/" + string(side)
}

func (s *fakeStore) LockUser(context.Context, domain.UserID) error { return nil }

func (s *fakeStore) GetMembership(_ context.Context, apartmentID domain.ApartmentID, userID domain.UserID) (domain.Membership, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	got, ok := s.rows[memberKey(apartmentID, userID)]
	if !ok {
		return domain.Membership{}, app.ErrNotFound
	}
	return got, nil
}

func (s *fakeStore) CountByUser(_ context.Context, userID domain.UserID) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, row := range s.rows {
		if row.UserID == userID {
			n++
		}
	}
	return n, nil
}

func (s *fakeStore) InsertSide(_ context.Context, apartmentID domain.ApartmentID, side domain.Side) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sides[sideKey(apartmentID, side)] = side
	return nil
}

func (s *fakeStore) InsertOwner(_ context.Context, m domain.Membership) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := memberKey(m.ApartmentID, m.UserID)
	if _, ok := s.rows[key]; ok {
		return domain.ErrAlreadyMember
	}
	for _, row := range s.rows {
		if row.ApartmentID == m.ApartmentID && row.Side == m.Side && row.Owner {
			return domain.ErrSideHasOwner
		}
	}
	s.rows[key] = m
	return nil
}

func (s *fakeStore) ListByUser(_ context.Context, userID domain.UserID) ([]domain.Membership, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []domain.Membership
	for _, row := range s.rows {
		if row.UserID == userID {
			out = append(out, row)
		}
	}
	return out, nil
}

func (s *fakeStore) ListByApartment(_ context.Context, apartmentID domain.ApartmentID) ([]domain.Membership, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []domain.Membership
	for _, row := range s.rows {
		if row.ApartmentID == apartmentID {
			out = append(out, row)
		}
	}
	return out, nil
}
