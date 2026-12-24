// Package grpcserver serves history.v1 on top of the Premium feed.
package grpcserver

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	historyv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/history/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/domain"
)

// Server implements historyv1.HistoryServiceServer.
type Server struct {
	historyv1.UnimplementedHistoryServiceServer
	list   *app.ListHistory
	logger *slog.Logger
}

func NewServer(list *app.ListHistory, logger *slog.Logger) *Server {
	return &Server{list: list, logger: logger}
}

// Bind returns a grpcx register hook so the composition root does not
// import google.golang.org/grpc.
func Bind(s *Server) func(*grpc.Server) {
	return func(srv *grpc.Server) {
		historyv1.RegisterHistoryServiceServer(srv, s)
	}
}

func (s *Server) ListHistory(ctx context.Context, req *historyv1.ListHistoryRequest) (*historyv1.ListHistoryResponse, error) {
	rows, err := s.list.Handle(ctx, req.GetUserId(), req.GetApartmentId())
	if err != nil {
		return nil, s.mapErr(ctx, "ListHistory", err)
	}
	out := make([]*historyv1.HistoryEntry, 0, len(rows))
	for _, row := range rows {
		out = append(out, &historyv1.HistoryEntry{
			Id: string(row.ID), Kind: string(row.Kind), At: row.At.UTC().Format("2006-01-02T15:04:05Z07:00"), Text: row.Text,
		})
	}
	return &historyv1.ListHistoryResponse{Entries: out}, nil
}

func (s *Server) mapErr(ctx context.Context, method string, err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidUserID), errors.Is(err, domain.ErrInvalidApartmentID):
		return status.Error(codes.InvalidArgument, err.Error()) //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrNotMember):
		return status.Error(codes.PermissionDenied, err.Error()) //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrPremiumRequired):
		return status.Error(codes.FailedPrecondition, "premium_required") //nolint:wrapcheck // gRPC status must stay a status error
	default:
		s.logger.ErrorContext(ctx, "rpc failed", "method", method, "err", err)
		return status.Error(codes.Internal, "internal error") //nolint:wrapcheck // gRPC status must stay a status error
	}
}
