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

	membershipv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/membership/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/adapters/grpcserver"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
)

const (
	apartmentID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	userID      = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	otherUser   = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
)

func TestClaimOwnerAndAuthorize(t *testing.T) {
	t.Parallel()
	client := start(t)

	_, err := client.ClaimOwner(rpcCtx(t), &membershipv1.ClaimOwnerRequest{
		ApartmentId:    apartmentID,
		UserId:         userID,
		Role:           "tenant",
		ApartmentLimit: 5,
	})
	require.NoError(t, err)

	got, err := client.Authorize(rpcCtx(t), &membershipv1.AuthorizeRequest{
		ApartmentId: apartmentID,
		UserId:      userID,
	})
	require.NoError(t, err)
	assert.Equal(t, "tenant", got.GetRole())
	assert.True(t, got.GetOwner())
	assert.Equal(t, int32(domain.DefaultTenantGeneration), got.GetTenantGeneration())

	_, err = client.Authorize(rpcCtx(t), &membershipv1.AuthorizeRequest{
		ApartmentId: apartmentID,
		UserId:      otherUser,
	})
	require.Error(t, err)
	assert.Equal(t, codes.PermissionDenied, status.Code(err))
}

func TestCreateInviteAndPremiumRequired(t *testing.T) {
	t.Parallel()
	client := start(t)
	_, err := client.ClaimOwner(rpcCtx(t), &membershipv1.ClaimOwnerRequest{
		ApartmentId:    apartmentID,
		UserId:         userID,
		Role:           "landlord",
		ApartmentLimit: 5,
	})
	require.NoError(t, err)

	created, err := client.CreateInvite(rpcCtx(t), &membershipv1.CreateInviteRequest{
		ApartmentId: apartmentID,
		UserId:      userID,
		Kind:        "counterparty",
	})
	require.NoError(t, err)
	assert.Equal(t, "counterparty", created.GetKind())
	assert.NotEmpty(t, created.GetCode())

	_, err = client.CreateInvite(rpcCtx(t), &membershipv1.CreateInviteRequest{
		ApartmentId: apartmentID,
		UserId:      userID,
		Kind:        "same_side",
	})
	require.Error(t, err)
	assert.Equal(t, codes.FailedPrecondition, status.Code(err))

	preview, err := client.PreviewInvite(rpcCtx(t), &membershipv1.PreviewInviteRequest{
		Code:   created.GetCode(),
		UserId: otherUser,
	})
	require.NoError(t, err)
	assert.Equal(t, apartmentID, preview.GetApartmentId())
	assert.Equal(t, "tenant", preview.GetRole())
	assert.Equal(t, "counterparty", preview.GetKind())
	assert.NotEmpty(t, preview.GetExpiresAt())

	_, err = client.Authorize(rpcCtx(t), &membershipv1.AuthorizeRequest{
		ApartmentId: apartmentID,
		UserId:      otherUser,
	})
	require.Error(t, err)
	assert.Equal(t, codes.PermissionDenied, status.Code(err))

	_, err = client.PreviewInvite(rpcCtx(t), &membershipv1.PreviewInviteRequest{
		Code:   "missing-code",
		UserId: otherUser,
	})
	require.Error(t, err)
	assert.Equal(t, codes.NotFound, status.Code(err))
}

func TestCloseTenantSideAndAuthorizeGeneration(t *testing.T) {
	t.Parallel()
	client := start(t)
	_, err := client.ClaimOwner(rpcCtx(t), &membershipv1.ClaimOwnerRequest{
		ApartmentId:    apartmentID,
		UserId:         userID,
		Role:           "landlord",
		ApartmentLimit: 5,
	})
	require.NoError(t, err)

	_, err = client.CloseTenantSide(rpcCtx(t), &membershipv1.CloseTenantSideRequest{
		ApartmentId: apartmentID,
		UserId:      userID,
	})
	require.NoError(t, err)

	got, err := client.Authorize(rpcCtx(t), &membershipv1.AuthorizeRequest{
		ApartmentId: apartmentID,
		UserId:      userID,
	})
	require.NoError(t, err)
	assert.Equal(t, int32(domain.DefaultTenantGeneration), got.GetTenantGeneration())

	_, err = client.ClaimOwner(rpcCtx(t), &membershipv1.ClaimOwnerRequest{
		ApartmentId:    apartmentID,
		UserId:         otherUser,
		Role:           "tenant",
		ApartmentLimit: 5,
	})
	require.NoError(t, err)
	_, err = client.CloseTenantSide(rpcCtx(t), &membershipv1.CloseTenantSideRequest{
		ApartmentId: apartmentID,
		UserId:      otherUser,
	})
	require.Error(t, err)
	assert.Equal(t, codes.PermissionDenied, status.Code(err))
}

func TestClaimOwnerRejectsBadRole(t *testing.T) {
	t.Parallel()
	client := start(t)
	_, err := client.ClaimOwner(rpcCtx(t), &membershipv1.ClaimOwnerRequest{
		ApartmentId:    apartmentID,
		UserId:         userID,
		Role:           "owner",
		ApartmentLimit: 1,
	})
	require.Error(t, err)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

func start(t *testing.T) membershipv1.MembershipServiceClient {
	t.Helper()
	store := newMemStore()
	logger := slog.New(slog.DiscardHandler)
	api := grpcserver.NewServer(
		app.NewClaimOwner(store, passthroughTx{}),
		app.NewAuthorize(store),
		app.NewListUserApartments(store),
		app.NewListMembers(store),
		app.NewCreateInvite(store, passthroughTx{}, denyPremium{}, systemClock{}, seqCode{}),
		app.NewAcceptInvite(store, passthroughTx{}, denyPremium{}, systemClock{}),
		app.NewPreviewInvite(store, systemClock{}),
		app.NewTransferOwnership(store, passthroughTx{}),
		app.NewRemoveMember(store, passthroughTx{}),
		app.NewCloseTenantSide(store, passthroughTx{}),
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
	client := membershipv1.NewMembershipServiceClient(conn)
	require.Eventually(t, func() bool {
		_, err := client.ListUserApartments(rpcCtx(t), &membershipv1.ListUserApartmentsRequest{UserId: userID})
		return err == nil
	}, 5*time.Second, 20*time.Millisecond)
	return client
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

func rpcCtx(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	t.Cleanup(cancel)
	return ctx
}

type denyPremium struct{}

func (denyPremium) HasPremium(context.Context, domain.UserID) (bool, error) { return false, nil }

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

type seqCode struct{}

func (seqCode) NewCode() (string, error) { return "grpc-invite-code", nil }

type passthroughTx struct{}

func (passthroughTx) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type memStore struct {
	rows        map[string]domain.Membership
	generations map[string]int
	invites     map[string]domain.Invite
}

func newMemStore() *memStore {
	return &memStore{
		rows:        make(map[string]domain.Membership),
		generations: make(map[string]int),
		invites:     make(map[string]domain.Invite),
	}
}

func sideKey(apartmentID domain.ApartmentID, side domain.Side) string {
	return string(apartmentID) + "/" + string(side)
}

func key(apartmentID domain.ApartmentID, userID domain.UserID) string {
	return string(apartmentID) + "/" + string(userID)
}

func (s *memStore) LockUser(context.Context, domain.UserID) error { return nil }

func (s *memStore) GetMembership(_ context.Context, apartmentID domain.ApartmentID, userID domain.UserID) (domain.Membership, error) {
	got, ok := s.rows[key(apartmentID, userID)]
	if !ok {
		return domain.Membership{}, app.ErrNotFound
	}
	return got, nil
}

func (s *memStore) CountByUser(_ context.Context, userID domain.UserID) (int, error) {
	n := 0
	for _, row := range s.rows {
		if row.UserID == userID {
			n++
		}
	}
	return n, nil
}

func (s *memStore) InsertSide(_ context.Context, apartmentID domain.ApartmentID, side domain.Side) error {
	key := sideKey(apartmentID, side)
	if _, ok := s.generations[key]; !ok {
		s.generations[key] = domain.DefaultTenantGeneration
	}
	return nil
}

func (s *memStore) InsertOwner(_ context.Context, m domain.Membership) error {
	s.rows[key(m.ApartmentID, m.UserID)] = m
	return nil
}

func (s *memStore) ListByUser(_ context.Context, userID domain.UserID) ([]domain.Membership, error) {
	var out []domain.Membership
	for _, row := range s.rows {
		if row.UserID == userID {
			out = append(out, row)
		}
	}
	return out, nil
}

func (s *memStore) ListByApartment(_ context.Context, apartmentID domain.ApartmentID) ([]domain.Membership, error) {
	var out []domain.Membership
	for _, row := range s.rows {
		if row.ApartmentID == apartmentID {
			out = append(out, row)
		}
	}
	return out, nil
}

func (s *memStore) GetTenantGeneration(_ context.Context, apartmentID domain.ApartmentID) (int, error) {
	got, ok := s.generations[sideKey(apartmentID, domain.SideTenant)]
	if !ok {
		return domain.DefaultTenantGeneration, nil
	}
	return got, nil
}

func (s *memStore) BumpTenantGeneration(_ context.Context, apartmentID domain.ApartmentID) error {
	key := sideKey(apartmentID, domain.SideTenant)
	got, ok := s.generations[key]
	if !ok {
		return app.ErrNotFound
	}
	s.generations[key] = got + 1
	return nil
}

func (s *memStore) DeleteSideMemberships(_ context.Context, apartmentID domain.ApartmentID, side domain.Side) error {
	for key, row := range s.rows {
		if row.ApartmentID == apartmentID && row.Side == side {
			delete(s.rows, key)
		}
	}
	return nil
}

func (s *memStore) DeleteInvitesBySide(context.Context, domain.ApartmentID, domain.Side) error {
	return nil
}

func (s *memStore) LockApartment(context.Context, domain.ApartmentID) error { return nil }

func (s *memStore) CountBySide(_ context.Context, apartmentID domain.ApartmentID, side domain.Side) (int, error) {
	n := 0
	for _, row := range s.rows {
		if row.ApartmentID == apartmentID && row.Side == side {
			n++
		}
	}
	return n, nil
}

func (s *memStore) InsertMember(_ context.Context, m domain.Membership) error {
	s.rows[key(m.ApartmentID, m.UserID)] = m
	return nil
}

func (s *memStore) UpdateRole(_ context.Context, apartmentID domain.ApartmentID, userID domain.UserID, role domain.Role) error {
	got, ok := s.rows[key(apartmentID, userID)]
	if !ok {
		return app.ErrNotFound
	}
	got.Role = role
	s.rows[key(apartmentID, userID)] = got
	return nil
}

func (s *memStore) ClearOwner(_ context.Context, apartmentID domain.ApartmentID, userID domain.UserID) error {
	got, ok := s.rows[key(apartmentID, userID)]
	if !ok {
		return app.ErrNotFound
	}
	got.Owner = false
	s.rows[key(apartmentID, userID)] = got
	return nil
}

func (s *memStore) SetOwner(_ context.Context, apartmentID domain.ApartmentID, userID domain.UserID) error {
	got, ok := s.rows[key(apartmentID, userID)]
	if !ok {
		return app.ErrNotFound
	}
	got.Owner = true
	s.rows[key(apartmentID, userID)] = got
	return nil
}

func (s *memStore) DeleteMembership(_ context.Context, apartmentID domain.ApartmentID, userID domain.UserID) error {
	delete(s.rows, key(apartmentID, userID))
	return nil
}

func (s *memStore) InsertInvite(_ context.Context, invite domain.Invite) error {
	s.invites[invite.Code] = invite
	return nil
}

func (s *memStore) GetInvite(_ context.Context, code string) (domain.Invite, error) {
	got, ok := s.invites[code]
	if !ok {
		return domain.Invite{}, app.ErrNotFound
	}
	return got, nil
}

func (s *memStore) GetInviteForUpdate(ctx context.Context, code string) (domain.Invite, error) {
	return s.GetInvite(ctx, code)
}

func (s *memStore) ExpireInvite(context.Context, string, time.Time) error { return app.ErrNotFound }
