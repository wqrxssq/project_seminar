package app_test

import (
	"context"
	"sync"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/domain"
)

type memStore struct {
	mu   sync.Mutex
	rows []domain.Entry
}

func (s *memStore) Insert(_ context.Context, entry domain.Entry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, row := range s.rows {
		if row.ApartmentID == entry.ApartmentID && row.SourceKey == entry.SourceKey {
			return nil
		}
	}
	s.rows = append(s.rows, entry)
	return nil
}

func (s *memStore) List(_ context.Context, apartmentID domain.ApartmentID) ([]domain.Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]domain.Entry, 0)
	for _, row := range s.rows {
		if row.ApartmentID == apartmentID {
			out = append(out, row)
		}
	}
	return out, nil
}

type stubMembership struct {
	roles   map[string]domain.Role
	members []domain.Member
}

func (s stubMembership) Authorize(_ context.Context, apartmentID domain.ApartmentID, userID domain.UserID) (domain.Role, error) {
	role, ok := s.roles[string(apartmentID)+"/"+string(userID)]
	if !ok {
		return "", domain.ErrNotMember
	}
	return role, nil
}

func (s stubMembership) ListMembers(context.Context, domain.ApartmentID) ([]domain.Member, error) {
	return s.members, nil
}

type stubPremium struct {
	users map[domain.UserID]bool
}

func (s stubPremium) HasPremium(_ context.Context, userID domain.UserID) (bool, error) {
	return s.users[userID], nil
}

type stubIDs struct{ n int }

func (s *stubIDs) NewEntryID() domain.EntryID {
	s.n++
	return domain.EntryID("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa" + string(rune('0'+s.n)))
}

type frozenClock struct{}

func (frozenClock) Now() time.Time { return time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC) }

type passthroughTx struct{}

func (passthroughTx) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}
