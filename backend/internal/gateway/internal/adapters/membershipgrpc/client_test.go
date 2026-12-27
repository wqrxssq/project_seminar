package membershipgrpc_test

import (
	"context"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/membershipgrpc"
	membershipv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/membership/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
)

type stubMembership struct {
	membershipv1.UnimplementedMembershipServiceServer
}

func (stubMembership) CreateInvite(_ context.Context, req *membershipv1.CreateInviteRequest) (*membershipv1.CreateInviteResponse, error) {
	if req.GetKind() == "same_side" {
		return nil, status.Error(codes.FailedPrecondition, "premium_required")
	}
	return &membershipv1.CreateInviteResponse{
		Code:      "invite-1",
		Kind:      req.GetKind(),
		ExpiresAt: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC).Format(time.RFC3339Nano),
	}, nil
}

func (stubMembership) PreviewInvite(_ context.Context, req *membershipv1.PreviewInviteRequest) (*membershipv1.PreviewInviteResponse, error) {
	if req.GetCode() == "expired" {
		return nil, status.Error(codes.FailedPrecondition, "invite_expired")
	}
	if req.GetCode() == "missing" {
		return nil, status.Error(codes.NotFound, "invite not found")
	}
	return &membershipv1.PreviewInviteResponse{
		ApartmentId: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		Role:        "tenant",
		Kind:        "counterparty",
		ExpiresAt:   time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC).Format(time.RFC3339Nano),
	}, nil
}

func (stubMembership) AcceptInvite(_ context.Context, req *membershipv1.AcceptInviteRequest) (*membershipv1.AcceptInviteResponse, error) {
	if req.GetCode() == "expired" {
		return nil, status.Error(codes.FailedPrecondition, "invite_expired")
	}
	return &membershipv1.AcceptInviteResponse{
		ApartmentId: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		Role:        "tenant",
		Owner:       true,
	}, nil
}

func (stubMembership) ListUserApartments(_ context.Context, req *membershipv1.ListUserApartmentsRequest) (*membershipv1.ListUserApartmentsResponse, error) {
	if req.GetUserId() == "bad" {
		return nil, status.Error(codes.InvalidArgument, "invalid user id")
	}
	return &membershipv1.ListUserApartmentsResponse{
		Memberships: []*membershipv1.Membership{
			{ApartmentId: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", Role: "landlord", Owner: true},
			{ApartmentId: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", Role: "tenant", Owner: true},
		},
	}, nil
}

func TestClientMapsInviteErrors(t *testing.T) {
	t.Parallel()
	client := startMembership(t)

	created, err := client.CreateInvite(rpcCtx(t), "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "counterparty")
	require.NoError(t, err)
	assert.Equal(t, "invite-1", created.Code)

	_, err = client.CreateInvite(rpcCtx(t), "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "same_side")
	require.ErrorIs(t, err, membershipgrpc.ErrPremiumRequired)

	_, err = client.AcceptInvite(rpcCtx(t), "expired", "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb")
	require.ErrorIs(t, err, membershipgrpc.ErrInviteExpired)

	preview, err := client.PreviewInvite(rpcCtx(t), "invite-1", "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb")
	require.NoError(t, err)
	assert.Equal(t, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", preview.ApartmentID)
	assert.Equal(t, "tenant", preview.Role)
	assert.Equal(t, "counterparty", preview.Kind)

	_, err = client.PreviewInvite(rpcCtx(t), "expired", "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb")
	require.ErrorIs(t, err, membershipgrpc.ErrInviteExpired)

	_, err = client.PreviewInvite(rpcCtx(t), "missing", "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb")
	require.ErrorIs(t, err, membershipgrpc.ErrInviteNotFound)
}

func TestClientListsUserApartments(t *testing.T) {
	t.Parallel()
	client := startMembership(t)

	got, err := client.ListUserApartments(rpcCtx(t), "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb")
	require.NoError(t, err)
	assert.Equal(t, []membershipgrpc.UserApartment{
		{ApartmentID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", Role: "landlord", Owner: true},
		{ApartmentID: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", Role: "tenant", Owner: true},
	}, got)

	_, err = client.ListUserApartments(rpcCtx(t), "bad")
	require.ErrorIs(t, err, membershipgrpc.ErrInvalidArgument)
}

func startMembership(t *testing.T) *membershipgrpc.Client {
	t.Helper()
	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- grpcx.Run(ctx, slog.New(slog.DiscardHandler), grpcx.Config{
			Addr: addr,
			Register: func(srv *grpc.Server) {
				membershipv1.RegisterMembershipServiceServer(srv, stubMembership{})
			},
		})
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	conn, err := grpcx.Dial(addr)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	client := membershipgrpc.New(conn)
	require.Eventually(t, func() bool {
		_, err := client.CreateInvite(rpcCtx(t), "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "counterparty")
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
