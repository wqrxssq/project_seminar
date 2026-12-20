package membershipgrpc_test

import (
	"context"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	membershipv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/membership/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/adapters/membershipgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
)

type stubMembership struct {
	membershipv1.UnimplementedMembershipServiceServer
	claim codes.Code
}

func (s stubMembership) ClaimOwner(context.Context, *membershipv1.ClaimOwnerRequest) (*membershipv1.ClaimOwnerResponse, error) {
	if s.claim != codes.OK {
		return nil, status.Error(s.claim, "mapped")
	}
	return &membershipv1.ClaimOwnerResponse{}, nil
}

func (stubMembership) ListUserApartments(context.Context, *membershipv1.ListUserApartmentsRequest) (*membershipv1.ListUserApartmentsResponse, error) {
	return &membershipv1.ListUserApartmentsResponse{}, nil
}

func TestClaimOwnerMapsDomainErrors(t *testing.T) {
	t.Parallel()

	client := start(t, stubMembership{claim: codes.InvalidArgument})
	err := client.ClaimOwner(rpcCtx(t), "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "landlord", 1)
	require.ErrorIs(t, err, domain.ErrInvalidRole)

	client = start(t, stubMembership{claim: codes.AlreadyExists})
	err = client.ClaimOwner(rpcCtx(t), "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "landlord", 1)
	require.ErrorIs(t, err, domain.ErrAlreadyMember)

	client = start(t, stubMembership{claim: codes.DeadlineExceeded})
	err = client.ClaimOwner(rpcCtx(t), "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "landlord", 1)
	require.ErrorIs(t, err, context.DeadlineExceeded)
}

func start(t *testing.T, impl membershipv1.MembershipServiceServer) *membershipgrpc.Client {
	t.Helper()
	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- grpcx.Run(ctx, slog.New(slog.DiscardHandler), grpcx.Config{
			Addr: addr,
			Register: func(srv *grpc.Server) {
				membershipv1.RegisterMembershipServiceServer(srv, impl)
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
		_, err := client.ListUserApartments(rpcCtx(t), "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb")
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
