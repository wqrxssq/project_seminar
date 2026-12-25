package httpapi

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/paymentsgrpc"
)

func (s *Server) GetPayment(ctx context.Context, req GetPaymentRequestObject) (GetPaymentResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return GetPayment401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	got, err := s.payments.GetPayment(ctx, userID, req.ApartmentId.String(), req.Month)
	if mapped, ok := paymentErrorGet(err); ok {
		return mapped, nil
	}
	if err != nil {
		return nil, err
	}
	dto, err := toPaymentDTO(got)
	if err != nil {
		return nil, err
	}
	return GetPayment200JSONResponse(dto), nil
}

func (s *Server) AttachPaymentReceipt(ctx context.Context, req AttachPaymentReceiptRequestObject) (AttachPaymentReceiptResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return AttachPaymentReceipt401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	if req.Body == nil {
		return AttachPaymentReceipt400JSONResponse{BadRequestJSONResponse: badRequest("missing body")}, nil
	}
	got, err := s.payments.AttachReceipt(
		ctx, userID, req.ApartmentId.String(), req.Month, string(req.Body.ContentType), int64(req.Body.ByteSize),
	)
	if mapped, ok := paymentErrorAttach(err); ok {
		return mapped, nil
	}
	if err != nil {
		return nil, err
	}
	dto, err := toFileWriteDTO(got)
	if err != nil {
		return nil, err
	}
	return AttachPaymentReceipt200JSONResponse(dto), nil
}

func (s *Server) SubmitPayment(ctx context.Context, req SubmitPaymentRequestObject) (SubmitPaymentResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return SubmitPayment401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	got, err := s.payments.SubmitPayment(ctx, userID, req.ApartmentId.String(), req.Month)
	if mapped, ok := paymentErrorSubmit(err); ok {
		return mapped, nil
	}
	if err != nil {
		return nil, err
	}
	dto, err := toPaymentDTO(got)
	if err != nil {
		return nil, err
	}
	return SubmitPayment200JSONResponse(dto), nil
}

func (s *Server) ConfirmPayment(ctx context.Context, req ConfirmPaymentRequestObject) (ConfirmPaymentResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return ConfirmPayment401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	got, err := s.payments.ConfirmPayment(ctx, userID, req.ApartmentId.String(), req.Month)
	if mapped, ok := paymentErrorConfirm(err); ok {
		return mapped, nil
	}
	if err != nil {
		return nil, err
	}
	dto, err := toPaymentDTO(got)
	if err != nil {
		return nil, err
	}
	return ConfirmPayment200JSONResponse(dto), nil
}

func paymentErrorGet(err error) (GetPaymentResponseObject, bool) {
	switch {
	case errors.Is(err, paymentsgrpc.ErrInvalidArgument):
		return GetPayment400JSONResponse{BadRequestJSONResponse: badRequest(err.Error())}, true
	case errors.Is(err, paymentsgrpc.ErrNotMember):
		return GetPayment403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, true
	default:
		return nil, false
	}
}

func paymentErrorAttach(err error) (AttachPaymentReceiptResponseObject, bool) {
	switch {
	case errors.Is(err, paymentsgrpc.ErrInvalidArgument):
		return AttachPaymentReceipt400JSONResponse{BadRequestJSONResponse: badRequest(err.Error())}, true
	case errors.Is(err, paymentsgrpc.ErrNotMember):
		return AttachPaymentReceipt403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, true
	case errors.Is(err, paymentsgrpc.ErrUnavailable):
		return AttachPaymentReceipt503JSONResponse{UnavailableJSONResponse: unavailable("media unavailable")}, true
	default:
		return nil, false
	}
}

func paymentErrorSubmit(err error) (SubmitPaymentResponseObject, bool) {
	switch {
	case errors.Is(err, paymentsgrpc.ErrInvalidArgument):
		return SubmitPayment400JSONResponse{BadRequestJSONResponse: badRequest(err.Error())}, true
	case errors.Is(err, paymentsgrpc.ErrNotMember):
		return SubmitPayment403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, true
	case errors.Is(err, paymentsgrpc.ErrTwoSides):
		return SubmitPayment409JSONResponse{ConflictJSONResponse: conflict("two sides close through confirmation")}, true
	default:
		return nil, false
	}
}

func paymentErrorConfirm(err error) (ConfirmPaymentResponseObject, bool) {
	switch {
	case errors.Is(err, paymentsgrpc.ErrInvalidArgument):
		return ConfirmPayment400JSONResponse{BadRequestJSONResponse: badRequest(err.Error())}, true
	case errors.Is(err, paymentsgrpc.ErrNotMember):
		return ConfirmPayment403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, true
	case errors.Is(err, paymentsgrpc.ErrCannotConfirm):
		return ConfirmPayment403JSONResponse{ForbiddenJSONResponse: forbidden("cannot_confirm", "cannot confirm payment")}, true
	default:
		return nil, false
	}
}

func toPaymentDTO(row paymentsgrpc.Payment) (Payment, error) {
	dto := Payment{Month: row.Month, Status: PaymentStatus(row.Status)}
	if row.ReceiptObjectID != "" {
		id, err := uuid.Parse(row.ReceiptObjectID)
		if err != nil {
			return Payment{}, fmt.Errorf("receipt object id: %w", err)
		}
		dto.ReceiptObjectId = &id
	}
	return dto, nil
}

func toFileWriteDTO(row paymentsgrpc.WriteResult) (FileWriteResult, error) {
	out := FileWriteResult{}
	if row.Status != "" {
		status := FileWriteResultStatus(row.Status)
		out.Status = &status
	}
	if row.Upload != nil {
		upload, err := toPaymentUploadDTO(*row.Upload)
		if err != nil {
			return FileWriteResult{}, err
		}
		out.Upload = &upload
	}
	return out, nil
}

func toPaymentUploadDTO(row paymentsgrpc.PresignedUpload) (PresignedUpload, error) {
	dto := PresignedUpload{Method: PresignedUploadMethod(row.Method), Url: row.URL}
	if len(row.Headers) > 0 {
		headers := row.Headers
		dto.Headers = &headers
	}
	if row.ExpiresAt != "" {
		expires, err := time.Parse(time.RFC3339, row.ExpiresAt)
		if err != nil {
			return PresignedUpload{}, fmt.Errorf("upload expiry: %w", err)
		}
		dto.ExpiresAt = &expires
	}
	return dto, nil
}
