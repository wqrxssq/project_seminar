package app_test

import (
	"context"
	"strconv"
	"sync"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

type immediateTx struct{}

func (immediateTx) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type fakeClock struct{ now time.Time }

func (c fakeClock) Now() time.Time { return c.now }

type seqCodes struct {
	n int
}

func (s *seqCodes) NewCode() (string, error) {
	s.n++
	return "invite-code-" + strconv.Itoa(s.n), nil
}

type fakePremium struct {
	allow map[domain.UserID]bool
	all   bool
}

func (p fakePremium) HasPremium(_ context.Context, userID domain.UserID) (bool, error) {
	if p.all {
		return true, nil
	}
	return p.allow[userID], nil
}

type fakeStore struct {
	mu          sync.Mutex
	rows        map[string]domain.Membership
	sides       map[string]domain.Side
	generations map[string]int
	invites     map[string]domain.Invite
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		rows:        make(map[string]domain.Membership),
		sides:       make(map[string]domain.Side),
		generations: make(map[string]int),
		invites:     make(map[string]domain.Invite),
	}
}

func memberKey(apartmentID domain.ApartmentID, userID domain.UserID) string {
	return string(apartmentID) + "/" + string(userID)
}

func sideKey(apartmentID domain.ApartmentID, side domain.Side) string {
	return string(apartmentID) + "/" + string(side)
}

func (s *fakeStore) LockUser(context.Context, domain.UserID) error { return nil }

func (s *fakeStore) LockApartment(context.Context, domain.ApartmentID) error { return nil }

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

func (s *fakeStore) CountBySide(_ context.Context, apartmentID domain.ApartmentID, side domain.Side) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, row := range s.rows {
		if row.ApartmentID == apartmentID && row.Side == side {
			n++
		}
	}
	return n, nil
}

func (s *fakeStore) InsertSide(_ context.Context, apartmentID domain.ApartmentID, side domain.Side) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := sideKey(apartmentID, side)
	s.sides[key] = side
	if _, ok := s.generations[key]; !ok {
		s.generations[key] = domain.DefaultTenantGeneration
	}
	return nil
}

func (s *fakeStore) InsertOwner(_ context.Context, m domain.Membership) error {
	return s.insert(m, true)
}

func (s *fakeStore) InsertMember(_ context.Context, m domain.Membership) error {
	return s.insert(m, false)
}

func (s *fakeStore) insert(m domain.Membership, owner bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := memberKey(m.ApartmentID, m.UserID)
	if _, ok := s.rows[key]; ok {
		return domain.ErrAlreadyMember
	}
	if owner {
		for _, row := range s.rows {
			if row.ApartmentID == m.ApartmentID && row.Side == m.Side && row.Owner {
				return domain.ErrSideHasOwner
			}
		}
	}
	s.rows[key] = m
	return nil
}

func (s *fakeStore) UpdateRole(_ context.Context, apartmentID domain.ApartmentID, userID domain.UserID, role domain.Role) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := memberKey(apartmentID, userID)
	got, ok := s.rows[key]
	if !ok {
		return app.ErrNotFound
	}
	got.Role = role
	s.rows[key] = got
	return nil
}

func (s *fakeStore) ClearOwner(_ context.Context, apartmentID domain.ApartmentID, userID domain.UserID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := memberKey(apartmentID, userID)
	got, ok := s.rows[key]
	if !ok {
		return app.ErrNotFound
	}
	got.Owner = false
	s.rows[key] = got
	return nil
}

func (s *fakeStore) SetOwner(_ context.Context, apartmentID domain.ApartmentID, userID domain.UserID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := memberKey(apartmentID, userID)
	got, ok := s.rows[key]
	if !ok {
		return app.ErrNotFound
	}
	got.Owner = true
	s.rows[key] = got
	return nil
}

func (s *fakeStore) DeleteMembership(_ context.Context, apartmentID domain.ApartmentID, userID domain.UserID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := memberKey(apartmentID, userID)
	if _, ok := s.rows[key]; !ok {
		return app.ErrNotFound
	}
	delete(s.rows, key)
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

func (s *fakeStore) GetTenantGeneration(_ context.Context, apartmentID domain.ApartmentID) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	got, ok := s.generations[sideKey(apartmentID, domain.SideTenant)]
	if !ok {
		return domain.DefaultTenantGeneration, nil
	}
	return got, nil
}

func (s *fakeStore) BumpTenantGeneration(_ context.Context, apartmentID domain.ApartmentID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := sideKey(apartmentID, domain.SideTenant)
	got, ok := s.generations[key]
	if !ok {
		return app.ErrNotFound
	}
	s.generations[key] = got + 1
	return nil
}

func (s *fakeStore) DeleteSideMemberships(_ context.Context, apartmentID domain.ApartmentID, side domain.Side) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, row := range s.rows {
		if row.ApartmentID == apartmentID && row.Side == side {
			delete(s.rows, key)
		}
	}
	return nil
}

func (s *fakeStore) DeleteInvitesBySide(_ context.Context, apartmentID domain.ApartmentID, side domain.Side) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for code := range s.invites {
		invite := s.invites[code]
		if invite.ApartmentID == apartmentID && invite.InvitedSide == side {
			delete(s.invites, code)
		}
	}
	return nil
}

func (s *fakeStore) InsertInvite(_ context.Context, invite domain.Invite) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.invites[invite.Code] = invite
	return nil
}

func (s *fakeStore) GetInvite(ctx context.Context, code string) (domain.Invite, error) {
	return s.GetInviteForUpdate(ctx, code)
}

func (s *fakeStore) GetInviteForUpdate(_ context.Context, code string) (domain.Invite, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	got, ok := s.invites[code]
	if !ok {
		return domain.Invite{}, app.ErrNotFound
	}
	return got, nil
}

func (s *fakeStore) ExpireInvite(_ context.Context, code string, expiresAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	got, ok := s.invites[code]
	if !ok {
		return app.ErrNotFound
	}
	got.ExpiresAt = expiresAt
	s.invites[code] = got
	return nil
}
