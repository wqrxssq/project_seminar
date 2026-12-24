// Package grpcserver serves identity.v1 on top of the login use cases.
package grpcserver

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	identityv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/identity/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
)

// Server implements identityv1.IdentityServiceServer.
type Server struct {
	identityv1.UnimplementedIdentityServiceServer
	issue   *app.IssueAccessToken
	request *app.RequestSignInCode
	create  *app.CreateSession
	refresh *app.RefreshSession
	revoke  *app.RevokeSession
	device  *app.PutDevice
	listDev *app.ListUserDevices
	logger  *slog.Logger
}

func NewServer(
	issue *app.IssueAccessToken,
	request *app.RequestSignInCode,
	create *app.CreateSession,
	refresh *app.RefreshSession,
	revoke *app.RevokeSession,
	device *app.PutDevice,
	listDev *app.ListUserDevices,
	logger *slog.Logger,
) *Server {
	return &Server{
		issue:   issue,
		request: request,
		create:  create,
		refresh: refresh,
		revoke:  revoke,
		device:  device,
		listDev: listDev,
		logger:  logger,
	}
}

// Bind returns a grpcx register hook so the composition root does not
// import google.golang.org/grpc.
func Bind(s *Server) func(*grpc.Server) {
	return func(srv *grpc.Server) {
		identityv1.RegisterIdentityServiceServer(srv, s)
	}
}

func (s *Server) IssueAccessToken(ctx context.Context, req *identityv1.IssueAccessTokenRequest) (*identityv1.IssueAccessTokenResponse, error) {
	token, expiresIn, err := s.issue.Handle(ctx, req.GetUserId())
	if errors.Is(err, domain.ErrInvalidUserID) {
		return nil, status.Error(codes.InvalidArgument, "invalid user id") //nolint:wrapcheck // gRPC status must stay a status error
	}
	if err != nil {
		return nil, s.internal(ctx, "IssueAccessToken", err)
	}
	return &identityv1.IssueAccessTokenResponse{
		AccessToken: token,
		ExpiresIn:   int32(expiresIn), //nolint:gosec // TTL is 900 seconds
	}, nil
}

func (s *Server) RequestSignInCode(ctx context.Context, req *identityv1.RequestSignInCodeRequest) (*identityv1.RequestSignInCodeResponse, error) {
	if err := s.request.Handle(ctx, req.GetPhone()); err != nil {
		return nil, s.mapErr(ctx, "RequestSignInCode", err)
	}
	return &identityv1.RequestSignInCodeResponse{}, nil
}

func (s *Server) CreateSession(ctx context.Context, req *identityv1.CreateSessionRequest) (*identityv1.CreateSessionResponse, error) {
	tokens, err := s.create.Handle(ctx, req.GetPhone(), req.GetCode())
	if err != nil {
		return nil, s.mapErr(ctx, "CreateSession", err)
	}
	return &identityv1.CreateSessionResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		ExpiresIn:    int32(tokens.ExpiresIn), //nolint:gosec // TTL is 900 seconds
	}, nil
}

func (s *Server) RefreshSession(ctx context.Context, req *identityv1.RefreshSessionRequest) (*identityv1.RefreshSessionResponse, error) {
	tokens, err := s.refresh.Handle(ctx, req.GetRefreshToken())
	if err != nil {
		return nil, s.mapErr(ctx, "RefreshSession", err)
	}
	return &identityv1.RefreshSessionResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		ExpiresIn:    int32(tokens.ExpiresIn), //nolint:gosec // TTL is 900 seconds
	}, nil
}

func (s *Server) RevokeSession(ctx context.Context, req *identityv1.RevokeSessionRequest) (*identityv1.RevokeSessionResponse, error) {
	if err := s.revoke.Handle(ctx, req.GetUserId(), req.GetSessionId()); err != nil {
		return nil, s.mapErr(ctx, "RevokeSession", err)
	}
	return &identityv1.RevokeSessionResponse{}, nil
}

func (s *Server) PutDevice(ctx context.Context, req *identityv1.PutDeviceRequest) (*identityv1.PutDeviceResponse, error) {
	if err := s.device.Handle(ctx, req.GetUserId(), req.GetPlatform(), req.GetPushToken(), req.GetTimezone()); err != nil {
		return nil, s.mapErr(ctx, "PutDevice", err)
	}
	return &identityv1.PutDeviceResponse{}, nil
}

func (s *Server) ListUserDevices(ctx context.Context, req *identityv1.ListUserDevicesRequest) (*identityv1.ListUserDevicesResponse, error) {
	rows, err := s.listDev.Handle(ctx, req.GetUserId())
	if err != nil {
		return nil, s.mapErr(ctx, "ListUserDevices", err)
	}
	out := make([]*identityv1.Device, 0, len(rows))
	for _, row := range rows {
		out = append(out, &identityv1.Device{
			Platform:  string(row.Platform),
			PushToken: row.PushToken,
			Timezone:  row.Timezone,
		})
	}
	return &identityv1.ListUserDevicesResponse{Devices: out}, nil
}

func (s *Server) mapErr(ctx context.Context, method string, err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidPhone),
		errors.Is(err, domain.ErrInvalidPlatform),
		errors.Is(err, domain.ErrInvalidPushToken),
		errors.Is(err, domain.ErrInvalidTimezone),
		errors.Is(err, domain.ErrInvalidUserID),
		errors.Is(err, domain.ErrInvalidSessionID):
		return status.Error(codes.InvalidArgument, "invalid argument") //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrSignInRejected),
		errors.Is(err, domain.ErrRefreshRejected),
		errors.Is(err, domain.ErrSessionNotFound),
		errors.Is(err, app.ErrUserNotFound):
		return status.Error(codes.Unauthenticated, "unauthenticated") //nolint:wrapcheck // gRPC status must stay a status error
	default:
		return s.internal(ctx, method, err)
	}
}

func (s *Server) internal(ctx context.Context, method string, err error) error {
	s.logger.ErrorContext(ctx, "rpc failed", "method", method, "err", err)
	return status.Error(codes.Internal, "internal error") //nolint:wrapcheck // gRPC status must stay a status error
}
