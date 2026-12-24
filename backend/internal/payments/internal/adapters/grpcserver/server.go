// Package grpcserver serves payments.v1 on top of the month-marker use cases.
package grpcserver

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	paymentsv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/payments/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/payments/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/payments/internal/domain"
)

// Server implements paymentsv1.PaymentsServiceServer.
type Server struct {
	paymentsv1.UnimplementedPaymentsServiceServer
	get     *app.GetPayment
	attach  *app.AttachReceipt
	submit  *app.SubmitPayment
	confirm *app.ConfirmPayment
	logger  *slog.Logger
}

func NewServer(get *app.GetPayment, attach *app.AttachReceipt, submit *app.SubmitPayment, confirm *app.ConfirmPayment, logger *slog.Logger) *Server {
	return &Server{get: get, attach: attach, submit: submit, confirm: confirm, logger: logger}
}

// Bind returns a grpcx register hook so the composition root does not
// import google.golang.org/grpc.
func Bind(s *Server) func(*grpc.Server) {
	return func(srv *grpc.Server) {
		paymentsv1.RegisterPaymentsServiceServer(srv, s)
	}
}

func (s *Server) GetPayment(ctx context.Context, req *paymentsv1.GetPaymentRequest) (*paymentsv1.GetPaymentResponse, error) {
	got, err := s.get.Handle(ctx, req.GetUserId(), req.GetApartmentId(), req.GetMonth())
	if err != nil {
		return nil, s.mapErr(ctx, "GetPayment", err)
	}
	return &paymentsv1.GetPaymentResponse{Payment: toPayment(got)}, nil
}

func (s *Server) AttachReceipt(ctx context.Context, req *paymentsv1.AttachReceiptRequest) (*paymentsv1.AttachReceiptResponse, error) {
	got, err := s.attach.Handle(ctx, req.GetUserId(), req.GetApartmentId(), req.GetMonth(), req.GetContentType(), req.GetByteSize())
	if err != nil {
		return nil, s.mapErr(ctx, "AttachReceipt", err)
	}
	return &paymentsv1.AttachReceiptResponse{Result: &paymentsv1.FileWriteResult{
		Status: got.Status,
		Upload: &paymentsv1.PresignedUpload{
			Method: got.Upload.Method, Url: got.Upload.URL, Headers: got.Upload.Headers, ExpiresAt: got.Upload.ExpiresAt,
		},
	}}, nil
}

func (s *Server) SubmitPayment(ctx context.Context, req *paymentsv1.SubmitPaymentRequest) (*paymentsv1.SubmitPaymentResponse, error) {
	got, err := s.submit.Handle(ctx, req.GetUserId(), req.GetApartmentId(), req.GetMonth())
	if err != nil {
		return nil, s.mapErr(ctx, "SubmitPayment", err)
	}
	return &paymentsv1.SubmitPaymentResponse{Payment: toPayment(got)}, nil
}

func (s *Server) ConfirmPayment(ctx context.Context, req *paymentsv1.ConfirmPaymentRequest) (*paymentsv1.ConfirmPaymentResponse, error) {
	got, err := s.confirm.Handle(ctx, req.GetUserId(), req.GetApartmentId(), req.GetMonth())
	if err != nil {
		return nil, s.mapErr(ctx, "ConfirmPayment", err)
	}
	return &paymentsv1.ConfirmPaymentResponse{Payment: toPayment(got)}, nil
}

func (s *Server) mapErr(ctx context.Context, method string, err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidUserID),
		errors.Is(err, domain.ErrInvalidApartmentID),
		errors.Is(err, domain.ErrInvalidMonth),
		errors.Is(err, domain.ErrInvalidFile),
		errors.Is(err, domain.ErrFileType),
		errors.Is(err, domain.ErrFileTooLarge):
		return status.Error(codes.InvalidArgument, err.Error()) //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrNotMember), errors.Is(err, domain.ErrCannotConfirm):
		return status.Error(codes.PermissionDenied, err.Error()) //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrTwoSides):
		return status.Error(codes.FailedPrecondition, err.Error()) //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrMediaUnavailable):
		return status.Error(codes.Unavailable, "media unavailable") //nolint:wrapcheck // gRPC status must stay a status error
	default:
		s.logger.ErrorContext(ctx, "rpc failed", "method", method, "err", err)
		return status.Error(codes.Internal, "internal error") //nolint:wrapcheck // gRPC status must stay a status error
	}
}

func toPayment(p domain.Payment) *paymentsv1.Payment {
	return &paymentsv1.Payment{Month: string(p.Month), Status: string(p.Status), ReceiptObjectId: string(p.ReceiptObjectID)}
}
