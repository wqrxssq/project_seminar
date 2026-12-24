// Package grpcserver serves notification.v1 preference RPCs.
package grpcserver

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	notificationv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/notification/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/domain"
)

// Server implements notificationv1.NotificationServiceServer.
type Server struct {
	notificationv1.UnimplementedNotificationServiceServer
	get    *app.GetPreferences
	update *app.UpdatePreferences
	logger *slog.Logger
}

func NewServer(get *app.GetPreferences, update *app.UpdatePreferences, logger *slog.Logger) *Server {
	return &Server{get: get, update: update, logger: logger}
}

// Bind returns a grpcx register hook so the composition root does not
// import google.golang.org/grpc.
func Bind(s *Server) func(*grpc.Server) {
	return func(srv *grpc.Server) {
		notificationv1.RegisterNotificationServiceServer(srv, s)
	}
}

func (s *Server) GetPreferences(ctx context.Context, req *notificationv1.GetPreferencesRequest) (*notificationv1.GetPreferencesResponse, error) {
	got, err := s.get.Handle(ctx, req.GetUserId())
	if err != nil {
		return nil, s.mapErr(ctx, "GetPreferences", err)
	}
	return &notificationv1.GetPreferencesResponse{Preferences: toPrefs(got)}, nil
}

func (s *Server) UpdatePreferences(ctx context.Context, req *notificationv1.UpdatePreferencesRequest) (*notificationv1.UpdatePreferencesResponse, error) {
	got, err := s.update.Handle(ctx, req.GetUserId(), req.Readings, req.Payments, req.Maintenance, req.DocumentDeadlines)
	if err != nil {
		return nil, s.mapErr(ctx, "UpdatePreferences", err)
	}
	return &notificationv1.UpdatePreferencesResponse{Preferences: toPrefs(got)}, nil
}

func (s *Server) mapErr(ctx context.Context, method string, err error) error {
	if errors.Is(err, domain.ErrInvalidUserID) {
		return status.Error(codes.InvalidArgument, err.Error()) //nolint:wrapcheck // gRPC status must stay a status error
	}
	s.logger.ErrorContext(ctx, "rpc failed", "method", method, "err", err)
	return status.Error(codes.Internal, "internal error") //nolint:wrapcheck // gRPC status must stay a status error
}

func toPrefs(p domain.Preferences) *notificationv1.Preferences {
	return &notificationv1.Preferences{
		Readings: p.Readings, Payments: p.Payments,
		Maintenance: p.Maintenance, DocumentDeadlines: p.DocumentDeadlines,
	}
}
