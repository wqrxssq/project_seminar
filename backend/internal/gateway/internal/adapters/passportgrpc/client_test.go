package passportgrpc_test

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

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/passportgrpc"
	passportv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/passport/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/grpcx"
)

type stubPassport struct {
	passportv1.UnimplementedPassportServiceServer
}

func (stubPassport) CreateApartment(_ context.Context, req *passportv1.CreateApartmentRequest) (*passportv1.CreateApartmentResponse, error) {
	return &passportv1.CreateApartmentResponse{Apartment: &passportv1.Apartment{
		Id:     "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		Role:   req.GetRole(),
		Status: "active",
	}}, nil
}

func (stubPassport) GetApartment(_ context.Context, req *passportv1.GetApartmentRequest) (*passportv1.GetApartmentResponse, error) {
	if req.GetApartmentId() == "cccccccc-cccc-4ccc-8ccc-cccccccccccc" {
		return nil, status.Error(codes.PermissionDenied, "not a member")
	}
	if req.GetApartmentId() != "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa" {
		return nil, status.Error(codes.NotFound, "apartment not found")
	}
	return &passportv1.GetApartmentResponse{Apartment: &passportv1.Apartment{
		Id:     req.GetApartmentId(),
		Role:   "landlord",
		Status: "active",
	}}, nil
}

func TestClientMapsApartmentErrors(t *testing.T) {
	t.Parallel()
	client := start(t, stubPassport{})

	created, err := client.CreateApartment(rpcCtx(t), "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "tenant")
	require.NoError(t, err)
	assert.Equal(t, "tenant", created.Role)

	_, err = client.GetApartment(rpcCtx(t), "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "cccccccc-cccc-4ccc-8ccc-cccccccccccc")
	require.ErrorIs(t, err, passportgrpc.ErrNotMember)

	_, err = client.GetApartment(rpcCtx(t), "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "dddddddd-dddd-4ddd-8ddd-dddddddddddd")
	require.ErrorIs(t, err, passportgrpc.ErrApartmentNotFound)
}

func (stubPassport) CreateRoom(_ context.Context, req *passportv1.CreateRoomRequest) (*passportv1.CreateRoomResponse, error) {
	if req.GetApartmentId() != "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa" {
		return nil, status.Error(codes.NotFound, "not found")
	}
	return &passportv1.CreateRoomResponse{Room: &passportv1.Room{Id: "11111111-1111-4111-8111-111111111111", Name: req.GetName()}}, nil
}

func TestClientMapsRoomNotFound(t *testing.T) {
	t.Parallel()
	client := start(t, stubPassport{})

	created, err := client.CreateRoom(rpcCtx(t), "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "Кухня")
	require.NoError(t, err)
	assert.Equal(t, "Кухня", created.Name)

	_, err = client.CreateRoom(rpcCtx(t), "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "dddddddd-dddd-4ddd-8ddd-dddddddddddd", "Кухня")
	require.ErrorIs(t, err, passportgrpc.ErrNotFound)
}

func start(t *testing.T, impl passportv1.PassportServiceServer) *passportgrpc.Client {
	t.Helper()
	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- grpcx.Run(ctx, slog.New(slog.DiscardHandler), grpcx.Config{
			Addr: addr,
			Register: func(srv *grpc.Server) {
				passportv1.RegisterPassportServiceServer(srv, impl)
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
	client := passportgrpc.New(conn)
	require.Eventually(t, func() bool {
		_, err := client.CreateApartment(rpcCtx(t), "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "landlord")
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
