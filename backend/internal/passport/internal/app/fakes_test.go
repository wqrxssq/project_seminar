package app_test

import (
	"context"
	"sync"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

type memEvents struct {
	replaced []domain.Appliance
}

func (e *memEvents) ApplianceReplaced(_ context.Context, appliance domain.Appliance) error {
	e.replaced = append(e.replaced, appliance)
	return nil
}

type immediateTx struct{}

func (immediateTx) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type fixedIDs struct{ id domain.ApartmentID }

func (f fixedIDs) NewApartmentID() domain.ApartmentID { return f.id }

func (fixedIDs) NewRoomID() domain.RoomID {
	return "11111111-1111-4111-8111-111111111111"
}

func (fixedIDs) NewApplianceID() domain.ApplianceID {
	return "22222222-2222-4222-8222-222222222222"
}

type seqIDs struct {
	ids []domain.ApartmentID
	n   int
}

func (s *seqIDs) NewApartmentID() domain.ApartmentID {
	id := s.ids[s.n]
	s.n++
	return id
}

func (s *seqIDs) NewRoomID() domain.RoomID {
	return domain.RoomID(s.NewApartmentID())
}

func (s *seqIDs) NewApplianceID() domain.ApplianceID {
	return domain.ApplianceID(s.NewApartmentID())
}

type allowAll struct{ limit int }

func (a allowAll) ApartmentLimit(context.Context, domain.UserID) (int, error) {
	return a.limit, nil
}

type memStore struct {
	mu          sync.Mutex
	rows        map[domain.ApartmentID]domain.Apartment
	rooms       map[domain.RoomID]domain.Room
	appliances  map[domain.ApplianceID]domain.Appliance
	activateErr error
}

func newMemStore() *memStore {
	return &memStore{
		rows:       make(map[domain.ApartmentID]domain.Apartment),
		rooms:      make(map[domain.RoomID]domain.Room),
		appliances: make(map[domain.ApplianceID]domain.Appliance),
	}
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

func (s *memStore) ListActiveIDs(ctx context.Context) ([]domain.ApartmentID, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]domain.ApartmentID, 0, len(s.rows))
	for id, apt := range s.rows {
		if apt.Status == domain.StatusActive {
			out = append(out, id)
		}
	}
	return out, nil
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

func (s *memStore) InsertRoom(ctx context.Context, room domain.Room) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rooms[room.ID] = room
	return nil
}

func (s *memStore) GetRoom(ctx context.Context, apartmentID domain.ApartmentID, roomID domain.RoomID) (domain.Room, error) {
	if err := ctx.Err(); err != nil {
		return domain.Room{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	room, ok := s.rooms[roomID]
	if !ok || room.ApartmentID != apartmentID {
		return domain.Room{}, app.ErrNotFound
	}
	return room, nil
}

func (s *memStore) UpdateRoom(ctx context.Context, room domain.Room) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.rooms[room.ID]
	if !ok || current.ApartmentID != room.ApartmentID {
		return app.ErrNotFound
	}
	s.rooms[room.ID] = room
	return nil
}

func (s *memStore) ListRooms(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Room, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []domain.Room
	for _, room := range s.rooms {
		if room.ApartmentID == apartmentID {
			out = append(out, room)
		}
	}
	return out, nil
}

func (s *memStore) ListRoomsByApartmentIDs(ctx context.Context, ids []domain.ApartmentID) ([]domain.Room, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	want := make(map[domain.ApartmentID]struct{}, len(ids))
	for _, id := range ids {
		want[id] = struct{}{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []domain.Room
	for _, room := range s.rooms {
		if _, ok := want[room.ApartmentID]; ok {
			out = append(out, room)
		}
	}
	return out, nil
}

func (s *memStore) InsertAppliance(ctx context.Context, appliance domain.Appliance) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.appliances[appliance.ID] = appliance
	return nil
}

func (s *memStore) GetAppliance(ctx context.Context, apartmentID domain.ApartmentID, applianceID domain.ApplianceID) (domain.Appliance, error) {
	if err := ctx.Err(); err != nil {
		return domain.Appliance{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	appliance, ok := s.appliances[applianceID]
	if !ok || appliance.ApartmentID != apartmentID {
		return domain.Appliance{}, app.ErrNotFound
	}
	return appliance, nil
}

func (s *memStore) UpdateAppliance(ctx context.Context, appliance domain.Appliance) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.appliances[appliance.ID]
	if !ok || current.ApartmentID != appliance.ApartmentID {
		return app.ErrNotFound
	}
	s.appliances[appliance.ID] = appliance
	return nil
}

func (s *memStore) ListAppliances(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Appliance, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []domain.Appliance
	for _, appliance := range s.appliances {
		if appliance.ApartmentID == apartmentID {
			out = append(out, appliance)
		}
	}
	return out, nil
}

func (s *memStore) ListAppliancesByApartmentIDs(ctx context.Context, ids []domain.ApartmentID) ([]domain.Appliance, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	want := make(map[domain.ApartmentID]struct{}, len(ids))
	for _, id := range ids {
		want[id] = struct{}{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []domain.Appliance
	for _, appliance := range s.appliances {
		if _, ok := want[appliance.ApartmentID]; ok {
			out = append(out, appliance)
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

func (m *fakeMembership) addMember(apartmentID domain.ApartmentID, userID domain.UserID, role domain.Role) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.byUser[userID] = append(m.byUser[userID], app.UserApartment{ApartmentID: apartmentID, Role: role})
	m.members[apartmentID] = append(m.members[apartmentID], domain.Member{UserID: userID, Role: role, Owner: false})
}

func (m *fakeMembership) ListMembers(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Member, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]domain.Member(nil), m.members[apartmentID]...), nil
}
