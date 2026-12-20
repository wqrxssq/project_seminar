// Package grpcserver serves identity.v1 on top of the token use case.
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
	issue  *app.IssueAccessToken
	logger *slog.Logger
}

func NewServer(issue *app.IssueAccessToken, logger *slog.Logger) *Server {
	return &Server{issue: issue, logger: logger}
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

func (s *Server) internal(ctx context.Context, method string, err error) error {
	s.logger.ErrorContext(ctx, "rpc failed", "method", method, "err", err)
	return status.Error(codes.Internal, "internal error") //nolint:wrapcheck // gRPC status must stay a status error
}
