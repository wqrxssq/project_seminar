// Package grpcserver serves billing.v1 on top of the entitlement use cases.
package grpcserver

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
	billingv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/billing/v1"
)

// Server implements billingv1.BillingServiceServer.
type Server struct {
	billingv1.UnimplementedBillingServiceServer
	get     *app.GetEntitlement
	submit  *app.SubmitPurchase
	limit   *app.ApartmentLimit
	premium *app.HasPremium
	apply   *app.ApplyStoreNotification
	logger  *slog.Logger
}

func NewServer(
	get *app.GetEntitlement,
	submit *app.SubmitPurchase,
	limit *app.ApartmentLimit,
	premium *app.HasPremium,
	apply *app.ApplyStoreNotification,
	logger *slog.Logger,
) *Server {
	return &Server{get: get, submit: submit, limit: limit, premium: premium, apply: apply, logger: logger}
}

// Bind returns a grpcx register hook so the composition root does not
// import google.golang.org/grpc.
func Bind(s *Server) func(*grpc.Server) {
	return func(srv *grpc.Server) {
		billingv1.RegisterBillingServiceServer(srv, s)
	}
}

func (s *Server) GetEntitlement(ctx context.Context, req *billingv1.GetEntitlementRequest) (*billingv1.GetEntitlementResponse, error) {
	got, err := s.get.Handle(ctx, req.GetUserId())
	if err != nil {
		return nil, s.mapErr(ctx, "GetEntitlement", err)
	}
	return &billingv1.GetEntitlementResponse{Entitlement: toProto(got)}, nil
}

func (s *Server) SubmitPurchase(ctx context.Context, req *billingv1.SubmitPurchaseRequest) (*billingv1.SubmitPurchaseResponse, error) {
	got, err := s.submit.Handle(ctx, req.GetUserId(), req.GetStore(), req.GetReceipt())
	if err != nil {
		return nil, s.mapErr(ctx, "SubmitPurchase", err)
	}
	return &billingv1.SubmitPurchaseResponse{Entitlement: toProto(got)}, nil
}

func (s *Server) ApartmentLimit(ctx context.Context, req *billingv1.ApartmentLimitRequest) (*billingv1.ApartmentLimitResponse, error) {
	limit, err := s.limit.Handle(ctx, req.GetUserId())
	if err != nil {
		return nil, s.mapErr(ctx, "ApartmentLimit", err)
	}
	return &billingv1.ApartmentLimitResponse{ApartmentLimit: int32(limit)}, nil //nolint:gosec // limit is 1 or 5
}

func (s *Server) HasPremium(ctx context.Context, req *billingv1.HasPremiumRequest) (*billingv1.HasPremiumResponse, error) {
	ok, err := s.premium.Handle(ctx, req.GetUserId())
	if err != nil {
		return nil, s.mapErr(ctx, "HasPremium", err)
	}
	return &billingv1.HasPremiumResponse{Premium: ok}, nil
}

func (s *Server) ApplyStoreNotification(ctx context.Context, req *billingv1.ApplyStoreNotificationRequest) (*billingv1.ApplyStoreNotificationResponse, error) {
	err := s.apply.Handle(ctx, req.GetStore(), req.GetPayload(), app.NotifyAuth{
		Secret:        req.GetNotifySecret(),
		Authorization: req.GetAuthorization(),
	})
	if err != nil {
		return nil, s.mapErr(ctx, "ApplyStoreNotification", err)
	}
	return &billingv1.ApplyStoreNotificationResponse{}, nil
}

func (s *Server) mapErr(ctx context.Context, method string, err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidUserID),
		errors.Is(err, domain.ErrInvalidApartmentID),
		errors.Is(err, domain.ErrInvalidStore),
		errors.Is(err, domain.ErrInvalidReceipt),
		errors.Is(err, domain.ErrInvalidPlan),
		errors.Is(err, domain.ErrInvalidNotification):
		return status.Error(codes.InvalidArgument, "invalid argument") //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrNotifyUnauthorized):
		return status.Error(codes.Unauthenticated, "unauthorized") //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrTenantCannotPurchase):
		return status.Error(codes.PermissionDenied, "tenant_cannot_purchase") //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrReceiptUsed):
		return status.Error(codes.AlreadyExists, "receipt_used") //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrStoreUnavailable):
		return status.Error(codes.Unavailable, "store unavailable") //nolint:wrapcheck // gRPC status must stay a status error
	default:
		return s.internal(ctx, method, err)
	}
}

func (s *Server) internal(ctx context.Context, method string, err error) error {
	s.logger.ErrorContext(ctx, "rpc failed", "method", method, "err", err)
	return status.Error(codes.Internal, "internal error") //nolint:wrapcheck // gRPC status must stay a status error
}

func toProto(ent domain.Entitlement) *billingv1.Entitlement {
	expires := ""
	if !ent.ExpiresAt.IsZero() {
		expires = ent.ExpiresAt.UTC().Format(time.RFC3339)
	}
	return &billingv1.Entitlement{
		Plan:            string(ent.Plan),
		ApartmentLimit:  int32(ent.ApartmentLimit),  //nolint:gosec // limit is 1 or 5
		MonthlyPriceRub: int32(ent.MonthlyPriceRUB), //nolint:gosec // price is 199-499
		ExpiresAt:       expires,
	}
}
