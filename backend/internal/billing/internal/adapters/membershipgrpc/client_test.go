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

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/adapters/membershipgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
	membershipv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/membership/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
)

type stubMembership struct {
	membershipv1.UnimplementedMembershipServiceServer
}

func (stubMembership) ListUserApartments(context.Context, *membershipv1.ListUserApartmentsRequest) (*membershipv1.ListUserApartmentsResponse, error) {
	return &membershipv1.ListUserApartmentsResponse{
		Memberships: []*membershipv1.Membership{
			{ApartmentId: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", Role: "tenant"},
		},
	}, nil
}

func (stubMembership) ListMembers(context.Context, *membershipv1.ListMembersRequest) (*membershipv1.ListMembersResponse, error) {
	return &membershipv1.ListMembersResponse{
		Members: []*membershipv1.Member{
			{UserId: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", Role: "landlord"},
			{UserId: "dddddddd-dddd-4ddd-8ddd-dddddddddddd", Role: "tenant"},
		},
	}, nil
}

func TestClientReadsOccupancyForNFR8(t *testing.T) {
	t.Parallel()
	client := start(t)
	userID, err := domain.ParseUserID("dddddddd-dddd-4ddd-8ddd-dddddddddddd")
	require.NoError(t, err)
	apartmentID, err := domain.ParseApartmentID("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	require.NoError(t, err)

	occupancy, err := client.ListUserApartments(rpcCtx(t), userID)
	require.NoError(t, err)
	require.Len(t, occupancy, 1)
	assert.Equal(t, apartmentID, occupancy[0].ApartmentID)
	assert.Equal(t, domain.RoleTenant, occupancy[0].Role)

	members, err := client.ListMembers(rpcCtx(t), apartmentID)
	require.NoError(t, err)
	require.Len(t, members, 2)
	assert.Equal(t, domain.RoleLandlord, members[0].Role)
	assert.Equal(t, domain.RoleTenant, members[1].Role)
	assert.True(t, domain.LandlordPresent(members))
}

func start(t *testing.T) *membershipgrpc.Client {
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
		userID, err := domain.ParseUserID("dddddddd-dddd-4ddd-8ddd-dddddddddddd")
		if err != nil {
			return false
		}
		_, err = client.ListUserApartments(rpcCtx(t), userID)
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
