// Package grpcserver serves passport.v1 on top of the apartment use cases.
package grpcserver

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	passportv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/passport/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

// Server implements passportv1.PassportServiceServer.
type Server struct {
	passportv1.UnimplementedPassportServiceServer
	create *app.CreateApartment
	list   *app.ListApartments
	get    *app.GetApartment
	logger *slog.Logger
}

func NewServer(create *app.CreateApartment, list *app.ListApartments, get *app.GetApartment, logger *slog.Logger) *Server {
	return &Server{create: create, list: list, get: get, logger: logger}
}

// Bind returns a grpcx register hook so the composition root does not
// import google.golang.org/grpc.
func Bind(s *Server) func(*grpc.Server) {
	return func(srv *grpc.Server) {
		passportv1.RegisterPassportServiceServer(srv, s)
	}
}

func (s *Server) CreateApartment(ctx context.Context, req *passportv1.CreateApartmentRequest) (*passportv1.CreateApartmentResponse, error) {
	view, err := s.create.Handle(ctx, req.GetUserId(), req.GetRole())
	if err != nil {
		return nil, s.mapErr(ctx, "CreateApartment", err)
	}
	return &passportv1.CreateApartmentResponse{Apartment: toProto(view)}, nil
}

func (s *Server) ListApartments(ctx context.Context, req *passportv1.ListApartmentsRequest) (*passportv1.ListApartmentsResponse, error) {
	views, err := s.list.Handle(ctx, req.GetUserId())
	if err != nil {
		return nil, s.mapErr(ctx, "ListApartments", err)
	}
	out := make([]*passportv1.Apartment, 0, len(views))
	for _, view := range views {
		out = append(out, toProto(view))
	}
	return &passportv1.ListApartmentsResponse{Apartments: out}, nil
}

func (s *Server) GetApartment(ctx context.Context, req *passportv1.GetApartmentRequest) (*passportv1.GetApartmentResponse, error) {
	view, err := s.get.Handle(ctx, req.GetUserId(), req.GetApartmentId())
	if err != nil {
		return nil, s.mapErr(ctx, "GetApartment", err)
	}
	return &passportv1.GetApartmentResponse{Apartment: toProto(view)}, nil
}

func (s *Server) mapErr(ctx context.Context, method string, err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidApartmentID),
		errors.Is(err, domain.ErrInvalidUserID),
		errors.Is(err, domain.ErrInvalidRole):
		return status.Error(codes.InvalidArgument, "invalid argument") //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrNotMember):
		return status.Error(codes.PermissionDenied, "not a member") //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrApartmentLimit):
		return status.Error(codes.ResourceExhausted, "apartment_limit") //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrAlreadyMember):
		return status.Error(codes.AlreadyExists, "conflict") //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrApartmentNotFound):
		return status.Error(codes.NotFound, "apartment not found") //nolint:wrapcheck // gRPC status must stay a status error
	default:
		return s.internal(ctx, method, err)
	}
}

func (s *Server) internal(ctx context.Context, method string, err error) error {
	s.logger.ErrorContext(ctx, "rpc failed", "method", method, "err", err)
	return status.Error(codes.Internal, "internal error") //nolint:wrapcheck // gRPC status must stay a status error
}

func toProto(view domain.View) *passportv1.Apartment {
	members := make([]*passportv1.Member, 0, len(view.Members))
	for _, m := range view.Members {
		members = append(members, &passportv1.Member{
			UserId: string(m.UserID),
			Role:   string(m.Role),
			Owner:  m.Owner,
		})
	}
	return &passportv1.Apartment{
		Id:         string(view.Apartment.ID),
		Role:       string(view.Role),
		Status:     string(view.Apartment.Status),
		Rooms:      []*passportv1.Room{},
		Appliances: []*passportv1.Appliance{},
		Members:    members,
	}
}
