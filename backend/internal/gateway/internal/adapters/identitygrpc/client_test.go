package identitygrpc_test

import (
	"context"
	"log/slog"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/identitygrpc"
	identityv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/identity/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
)

type stubIdentity struct {
	identityv1.UnimplementedIdentityServiceServer
}

func (stubIdentity) RequestSignInCode(_ context.Context, req *identityv1.RequestSignInCodeRequest) (*identityv1.RequestSignInCodeResponse, error) {
	if req.GetPhone() != "+79991234567" {
		return nil, status.Error(codes.InvalidArgument, "invalid argument")
	}
	return &identityv1.RequestSignInCodeResponse{}, nil
}

func (stubIdentity) CreateSession(_ context.Context, req *identityv1.CreateSessionRequest) (*identityv1.CreateSessionResponse, error) {
	if req.GetCode() != "123456" {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}
	return &identityv1.CreateSessionResponse{AccessToken: "a", RefreshToken: "r", ExpiresIn: 900}, nil
}

func TestClientMapsLoginErrors(t *testing.T) {
	t.Parallel()
	client := start(t, stubIdentity{})

	require.NoError(t, client.RequestSignInCode(t.Context(), "+79991234567"))
	err := client.RequestSignInCode(t.Context(), "8999")
	require.ErrorIs(t, err, identitygrpc.ErrInvalidArgument)

	session, err := client.CreateSession(t.Context(), "+79991234567", "123456")
	require.NoError(t, err)
	assert.Equal(t, identitygrpc.Session{AccessToken: "a", RefreshToken: "r", ExpiresIn: 900}, session)

	_, err = client.CreateSession(t.Context(), "+79991234567", "000000")
	require.ErrorIs(t, err, identitygrpc.ErrUnauthenticated)
}

func start(t *testing.T, srv identityv1.IdentityServiceServer) *identitygrpc.Client {
	t.Helper()
	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- grpcx.Run(ctx, slog.New(slog.DiscardHandler), grpcx.Config{
			Addr: addr,
			Register: func(s *grpc.Server) {
				identityv1.RegisterIdentityServiceServer(s, srv)
			},
		})
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	require.NoError(t, grpcx.WaitReady(t.Context(), addr))

	conn, err := grpcx.Dial(addr)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	return identitygrpc.New(conn)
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
