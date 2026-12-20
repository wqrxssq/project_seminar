// Package grpcserver serves membership.v1 on top of the access use cases.
package grpcserver

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	membershipv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/membership/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

// Server implements membershipv1.MembershipServiceServer.
type Server struct {
	membershipv1.UnimplementedMembershipServiceServer
	claim     *app.ClaimOwner
	authorize *app.Authorize
	listUser  *app.ListUserApartments
	listMem   *app.ListMembers
	logger    *slog.Logger
}

func NewServer(
	claim *app.ClaimOwner,
	authorize *app.Authorize,
	listUser *app.ListUserApartments,
	listMem *app.ListMembers,
	logger *slog.Logger,
) *Server {
	return &Server{claim: claim, authorize: authorize, listUser: listUser, listMem: listMem, logger: logger}
}

// Bind returns a grpcx register hook so the composition root does not
// import google.golang.org/grpc.
func Bind(s *Server) func(*grpc.Server) {
	return func(srv *grpc.Server) {
		membershipv1.RegisterMembershipServiceServer(srv, s)
	}
}

func (s *Server) ClaimOwner(ctx context.Context, req *membershipv1.ClaimOwnerRequest) (*membershipv1.ClaimOwnerResponse, error) {
	err := s.claim.Handle(ctx, req.GetApartmentId(), req.GetUserId(), req.GetRole(), int(req.GetApartmentLimit()))
	if err != nil {
		return nil, s.mapErr(ctx, "ClaimOwner", err)
	}
	return &membershipv1.ClaimOwnerResponse{}, nil
}

func (s *Server) Authorize(ctx context.Context, req *membershipv1.AuthorizeRequest) (*membershipv1.AuthorizeResponse, error) {
	got, err := s.authorize.Handle(ctx, req.GetApartmentId(), req.GetUserId())
	if err != nil {
		return nil, s.mapErr(ctx, "Authorize", err)
	}
	return &membershipv1.AuthorizeResponse{Role: string(got.Role), Owner: got.Owner}, nil
}

func (s *Server) ListUserApartments(ctx context.Context, req *membershipv1.ListUserApartmentsRequest) (*membershipv1.ListUserApartmentsResponse, error) {
	rows, err := s.listUser.Handle(ctx, req.GetUserId())
	if err != nil {
		return nil, s.mapErr(ctx, "ListUserApartments", err)
	}
	out := make([]*membershipv1.Membership, 0, len(rows))
	for _, row := range rows {
		out = append(out, &membershipv1.Membership{
			ApartmentId: string(row.ApartmentID),
			Role:        string(row.Role),
			Owner:       row.Owner,
		})
	}
	return &membershipv1.ListUserApartmentsResponse{Memberships: out}, nil
}

func (s *Server) ListMembers(ctx context.Context, req *membershipv1.ListMembersRequest) (*membershipv1.ListMembersResponse, error) {
	rows, err := s.listMem.Handle(ctx, req.GetApartmentId())
	if err != nil {
		return nil, s.mapErr(ctx, "ListMembers", err)
	}
	out := make([]*membershipv1.Member, 0, len(rows))
	for _, row := range rows {
		out = append(out, &membershipv1.Member{
			UserId: string(row.UserID),
			Role:   string(row.Role),
			Owner:  row.Owner,
		})
	}
	return &membershipv1.ListMembersResponse{Members: out}, nil
}

func (s *Server) mapErr(ctx context.Context, method string, err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidApartmentID),
		errors.Is(err, domain.ErrInvalidUserID),
		errors.Is(err, domain.ErrInvalidRole),
		errors.Is(err, domain.ErrInvalidLimit):
		return status.Error(codes.InvalidArgument, "invalid argument") //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrNotMember):
		return status.Error(codes.PermissionDenied, "not a member") //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrApartmentLimit):
		return status.Error(codes.ResourceExhausted, "apartment_limit") //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrAlreadyMember),
		errors.Is(err, domain.ErrSideHasOwner):
		return status.Error(codes.AlreadyExists, "conflict") //nolint:wrapcheck // gRPC status must stay a status error
	default:
		return s.internal(ctx, method, err)
	}
}

func (s *Server) internal(ctx context.Context, method string, err error) error {
	s.logger.ErrorContext(ctx, "rpc failed", "method", method, "err", err)
	return status.Error(codes.Internal, "internal error") //nolint:wrapcheck // gRPC status must stay a status error
}
