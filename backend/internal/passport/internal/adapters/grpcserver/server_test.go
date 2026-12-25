package grpcserver_test

import (
	"context"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	passportv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/passport/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/adapters/grpcserver"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
)

const (
	userID    = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	otherUser = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
)

func TestCreateListGetApartment(t *testing.T) {
	t.Parallel()
	client := start(t)

	created, err := client.CreateApartment(rpcCtx(t), &passportv1.CreateApartmentRequest{
		UserId: userID,
		Role:   "landlord",
	})
	require.NoError(t, err)
	apt := created.GetApartment()
	require.NotEmpty(t, apt.GetId())
	assert.Equal(t, "active", apt.GetStatus())
	assert.Equal(t, "landlord", apt.GetRole())
	assert.Empty(t, apt.GetRooms())
	require.Len(t, apt.GetMembers(), 1)
	assert.True(t, apt.GetMembers()[0].GetOwner())

	listed, err := client.ListApartments(rpcCtx(t), &passportv1.ListApartmentsRequest{UserId: userID})
	require.NoError(t, err)
	require.Len(t, listed.GetApartments(), 1)

	got, err := client.GetApartment(rpcCtx(t), &passportv1.GetApartmentRequest{
		UserId:      userID,
		ApartmentId: apt.GetId(),
	})
	require.NoError(t, err)
	assert.Equal(t, apt.GetId(), got.GetApartment().GetId())

	ids, err := client.ListActiveApartmentIDs(rpcCtx(t), &passportv1.ListActiveApartmentIDsRequest{})
	require.NoError(t, err)
	assert.Contains(t, ids.GetApartmentIds(), apt.GetId())

	_, err = client.GetApartment(rpcCtx(t), &passportv1.GetApartmentRequest{
		UserId:      otherUser,
		ApartmentId: apt.GetId(),
	})
	require.Error(t, err)
	assert.Equal(t, codes.PermissionDenied, status.Code(err))
}

func TestCreateRoomAndApplianceVisibleOnGet(t *testing.T) {
	t.Parallel()
	client := start(t)

	created, err := client.CreateApartment(rpcCtx(t), &passportv1.CreateApartmentRequest{
		UserId: userID,
		Role:   "landlord",
	})
	require.NoError(t, err)
	apartmentID := created.GetApartment().GetId()

	room, err := client.CreateRoom(rpcCtx(t), &passportv1.CreateRoomRequest{
		UserId:      userID,
		ApartmentId: apartmentID,
		Name:        "Кухня",
	})
	require.NoError(t, err)
	assert.Equal(t, "Кухня", room.GetRoom().GetName())

	appliance, err := client.CreateAppliance(rpcCtx(t), &passportv1.CreateApplianceRequest{
		UserId:      userID,
		ApartmentId: apartmentID,
		Name:        "Плита",
		RoomId:      room.GetRoom().GetId(),
	})
	require.NoError(t, err)
	assert.Equal(t, room.GetRoom().GetId(), appliance.GetAppliance().GetRoomId())

	got, err := client.GetApartment(rpcCtx(t), &passportv1.GetApartmentRequest{
		UserId:      userID,
		ApartmentId: apartmentID,
	})
	require.NoError(t, err)
	require.Len(t, got.GetApartment().GetRooms(), 1)
	assert.Equal(t, "Кухня", got.GetApartment().GetRooms()[0].GetName())
	require.Len(t, got.GetApartment().GetAppliances(), 1)
	assert.Equal(t, room.GetRoom().GetId(), got.GetApartment().GetAppliances()[0].GetRoomId())

	_, err = client.CreateRoom(rpcCtx(t), &passportv1.CreateRoomRequest{
		UserId:      otherUser,
		ApartmentId: apartmentID,
		Name:        "Зал",
	})
	require.Error(t, err)
	assert.Equal(t, codes.PermissionDenied, status.Code(err))
}

func start(t *testing.T) passportv1.PassportServiceClient {
	t.Helper()
	store := newMemStore()
	members := newFakeMembership()
	logger := slog.New(slog.DiscardHandler)
	ids := seqIDs{}
	api := grpcserver.NewServer(
		app.NewCreateApartment(store, members, allowLimit{}, ids, passthroughTx{}),
		app.NewListApartments(store, members),
		app.NewGetApartment(store, members),
		app.NewListActiveApartmentIDs(store),
		app.NewCreateRoom(store, members, ids),
		app.NewUpdateRoom(store, members),
		app.NewCreateAppliance(store, members, ids),
		app.NewUpdateAppliance(store, members),
		app.NewReplaceAppliance(store, members, passthroughTx{}, nopEvents{}),
		logger,
	)

	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- grpcx.Run(ctx, logger, grpcx.Config{Addr: addr, Register: grpcserver.Bind(api)})
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})

	conn, err := grpcx.Dial(addr)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	client := passportv1.NewPassportServiceClient(conn)
	require.Eventually(t, func() bool {
		_, err := client.ListApartments(rpcCtx(t), &passportv1.ListApartmentsRequest{UserId: userID})
		return err == nil
	}, 5*time.Second, 20*time.Millisecond)
	return client
}

func rpcCtx(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func freeAddr(t *testing.T) string {
	t.Helper()
	var lc net.ListenConfig
	l, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := l.Addr().String()
	require.NoError(t, l.Close())
	return addr
}

type passthroughTx struct{}

func (passthroughTx) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type nopEvents struct{}

func (nopEvents) ApplianceReplaced(context.Context, domain.Appliance) error { return nil }

type seqIDs struct{}

func (seqIDs) NewApartmentID() domain.ApartmentID {
	return "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
}

func (seqIDs) NewRoomID() domain.RoomID {
	return "11111111-1111-4111-8111-111111111111"
}

func (seqIDs) NewApplianceID() domain.ApplianceID {
	return "22222222-2222-4222-8222-222222222222"
}

type memStore struct {
	rows       map[domain.ApartmentID]domain.Apartment
	rooms      map[domain.RoomID]domain.Room
	appliances map[domain.ApplianceID]domain.Appliance
}

func newMemStore() *memStore {
	return &memStore{
		rows:       make(map[domain.ApartmentID]domain.Apartment),
		rooms:      make(map[domain.RoomID]domain.Room),
		appliances: make(map[domain.ApplianceID]domain.Appliance),
	}
}

func (s *memStore) Insert(_ context.Context, apt domain.Apartment) error {
	s.rows[apt.ID] = apt
	return nil
}

func (s *memStore) Get(_ context.Context, id domain.ApartmentID) (domain.Apartment, error) {
	apt, ok := s.rows[id]
	if !ok {
		return domain.Apartment{}, app.ErrNotFound
	}
	return apt, nil
}

func (s *memStore) Activate(_ context.Context, id domain.ApartmentID) error {
	apt := s.rows[id]
	apt.Status = domain.StatusActive
	s.rows[id] = apt
	return nil
}

func (s *memStore) DeleteProvisioning(_ context.Context, id domain.ApartmentID) error {
	delete(s.rows, id)
	return nil
}

func (s *memStore) ListActiveIDs(_ context.Context) ([]domain.ApartmentID, error) {
	out := make([]domain.ApartmentID, 0, len(s.rows))
	for id, apt := range s.rows {
		if apt.Status == domain.StatusActive {
			out = append(out, id)
		}
	}
	return out, nil
}

func (s *memStore) ListActiveByIDs(_ context.Context, ids []domain.ApartmentID) ([]domain.Apartment, error) {
	var out []domain.Apartment
	for _, id := range ids {
		apt, ok := s.rows[id]
		if ok && apt.Status == domain.StatusActive {
			out = append(out, apt)
		}
	}
	return out, nil
}

func (s *memStore) InsertRoom(_ context.Context, room domain.Room) error {
	s.rooms[room.ID] = room
	return nil
}

func (s *memStore) GetRoom(_ context.Context, apartmentID domain.ApartmentID, roomID domain.RoomID) (domain.Room, error) {
	room, ok := s.rooms[roomID]
	if !ok || room.ApartmentID != apartmentID {
		return domain.Room{}, app.ErrNotFound
	}
	return room, nil
}

func (s *memStore) UpdateRoom(_ context.Context, room domain.Room) error {
	current, ok := s.rooms[room.ID]
	if !ok || current.ApartmentID != room.ApartmentID {
		return app.ErrNotFound
	}
	s.rooms[room.ID] = room
	return nil
}

func (s *memStore) ListRooms(_ context.Context, apartmentID domain.ApartmentID) ([]domain.Room, error) {
	var out []domain.Room
	for _, room := range s.rooms {
		if room.ApartmentID == apartmentID {
			out = append(out, room)
		}
	}
	return out, nil
}

func (s *memStore) ListRoomsByApartmentIDs(_ context.Context, ids []domain.ApartmentID) ([]domain.Room, error) {
	want := make(map[domain.ApartmentID]struct{}, len(ids))
	for _, id := range ids {
		want[id] = struct{}{}
	}
	var out []domain.Room
	for _, room := range s.rooms {
		if _, ok := want[room.ApartmentID]; ok {
			out = append(out, room)
		}
	}
	return out, nil
}

func (s *memStore) InsertAppliance(_ context.Context, appliance domain.Appliance) error {
	s.appliances[appliance.ID] = appliance
	return nil
}

func (s *memStore) GetAppliance(_ context.Context, apartmentID domain.ApartmentID, applianceID domain.ApplianceID) (domain.Appliance, error) {
	appliance, ok := s.appliances[applianceID]
	if !ok || appliance.ApartmentID != apartmentID {
		return domain.Appliance{}, app.ErrNotFound
	}
	return appliance, nil
}

func (s *memStore) UpdateAppliance(_ context.Context, appliance domain.Appliance) error {
	current, ok := s.appliances[appliance.ID]
	if !ok || current.ApartmentID != appliance.ApartmentID {
		return app.ErrNotFound
	}
	s.appliances[appliance.ID] = appliance
	return nil
}

func (s *memStore) ListAppliances(_ context.Context, apartmentID domain.ApartmentID) ([]domain.Appliance, error) {
	var out []domain.Appliance
	for _, appliance := range s.appliances {
		if appliance.ApartmentID == apartmentID {
			out = append(out, appliance)
		}
	}
	return out, nil
}

func (s *memStore) ListAppliancesByApartmentIDs(_ context.Context, ids []domain.ApartmentID) ([]domain.Appliance, error) {
	want := make(map[domain.ApartmentID]struct{}, len(ids))
	for _, id := range ids {
		want[id] = struct{}{}
	}
	var out []domain.Appliance
	for _, appliance := range s.appliances {
		if _, ok := want[appliance.ApartmentID]; ok {
			out = append(out, appliance)
		}
	}
	return out, nil
}

type fakeMembership struct {
	byUser  map[domain.UserID][]app.UserApartment
	members map[domain.ApartmentID][]domain.Member
}

func newFakeMembership() *fakeMembership {
	return &fakeMembership{
		byUser:  make(map[domain.UserID][]app.UserApartment),
		members: make(map[domain.ApartmentID][]domain.Member),
	}
}

func (m *fakeMembership) ClaimOwner(_ context.Context, apartmentID domain.ApartmentID, userID domain.UserID, role domain.Role, _ int) error {
	m.byUser[userID] = append(m.byUser[userID], app.UserApartment{ApartmentID: apartmentID, Role: role})
	m.members[apartmentID] = []domain.Member{{UserID: userID, Role: role, Owner: true}}
	return nil
}

func (m *fakeMembership) Authorize(_ context.Context, apartmentID domain.ApartmentID, userID domain.UserID) (domain.Role, error) {
	for _, member := range m.members[apartmentID] {
		if member.UserID == userID {
			return member.Role, nil
		}
	}
	return "", domain.ErrNotMember
}

func (m *fakeMembership) ListUserApartments(_ context.Context, userID domain.UserID) ([]app.UserApartment, error) {
	return append([]app.UserApartment(nil), m.byUser[userID]...), nil
}

func (m *fakeMembership) ListMembers(_ context.Context, apartmentID domain.ApartmentID) ([]domain.Member, error) {
	return append([]domain.Member(nil), m.members[apartmentID]...), nil
}

type allowLimit struct{}

func (allowLimit) ApartmentLimit(context.Context, domain.UserID) (int, error) {
	return 5, nil
}
