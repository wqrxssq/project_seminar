// Package grpcserver serves calendar.v1 on top of the task use cases.
package grpcserver

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/domain"
	calendarv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/calendar/v1"
)

// Server implements calendarv1.CalendarServiceServer.
type Server struct {
	calendarv1.UnimplementedCalendarServiceServer
	list     *app.ListTasks
	create   *app.CreateMaintenanceTask
	complete *app.CompleteMaintenanceTask
	logger   *slog.Logger
}

func NewServer(list *app.ListTasks, create *app.CreateMaintenanceTask, complete *app.CompleteMaintenanceTask, logger *slog.Logger) *Server {
	return &Server{list: list, create: create, complete: complete, logger: logger}
}

// Bind returns a grpcx register hook so the composition root does not
// import google.golang.org/grpc.
func Bind(s *Server) func(*grpc.Server) {
	return func(srv *grpc.Server) {
		calendarv1.RegisterCalendarServiceServer(srv, s)
	}
}

func (s *Server) ListTasks(ctx context.Context, req *calendarv1.ListTasksRequest) (*calendarv1.ListTasksResponse, error) {
	rows, err := s.list.Handle(ctx, req.GetUserId(), req.GetApartmentId(), req.GetMonth())
	if err != nil {
		return nil, s.mapErr(ctx, "ListTasks", err)
	}
	out := make([]*calendarv1.Task, 0, len(rows))
	for i := range rows {
		out = append(out, toTask(rows[i]))
	}
	return &calendarv1.ListTasksResponse{Tasks: out}, nil
}

func (s *Server) CreateMaintenanceTask(ctx context.Context, req *calendarv1.CreateMaintenanceTaskRequest) (*calendarv1.CreateMaintenanceTaskResponse, error) {
	got, err := s.create.Handle(ctx, req.GetUserId(), req.GetApartmentId(), req.GetTitle(), req.GetDueOn())
	if err != nil {
		return nil, s.mapErr(ctx, "CreateMaintenanceTask", err)
	}
	return &calendarv1.CreateMaintenanceTaskResponse{Task: toTask(got)}, nil
}

func (s *Server) CompleteMaintenanceTask(ctx context.Context, req *calendarv1.CompleteMaintenanceTaskRequest) (*calendarv1.CompleteMaintenanceTaskResponse, error) {
	got, err := s.complete.Handle(ctx, req.GetUserId(), req.GetApartmentId(), req.GetTaskId())
	if err != nil {
		return nil, s.mapErr(ctx, "CompleteMaintenanceTask", err)
	}
	return &calendarv1.CompleteMaintenanceTaskResponse{Task: toTask(got)}, nil
}

func (s *Server) mapErr(ctx context.Context, method string, err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidUserID),
		errors.Is(err, domain.ErrInvalidApartmentID),
		errors.Is(err, domain.ErrInvalidMonth),
		errors.Is(err, domain.ErrInvalidDate),
		errors.Is(err, domain.ErrInvalidTitle),
		errors.Is(err, domain.ErrInvalidTaskID),
		errors.Is(err, domain.ErrNotMaintenance):
		return status.Error(codes.InvalidArgument, err.Error()) //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrNotMember):
		return status.Error(codes.PermissionDenied, err.Error()) //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrTaskClosed):
		return status.Error(codes.FailedPrecondition, err.Error()) //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrApartmentNotFound),
		errors.Is(err, domain.ErrTaskNotFound):
		return status.Error(codes.NotFound, err.Error()) //nolint:wrapcheck // gRPC status must stay a status error
	default:
		s.logger.ErrorContext(ctx, "rpc failed", "method", method, "err", err)
		return status.Error(codes.Internal, "internal error") //nolint:wrapcheck // gRPC status must stay a status error
	}
}

func toTask(task domain.Task) *calendarv1.Task {
	return &calendarv1.Task{
		Id: string(task.ID), Kind: string(task.Kind), Status: string(task.Status),
		Month: string(task.Month), DueOn: string(task.DueOn), MeterId: string(task.MeterID), Title: task.Title,
	}
}
