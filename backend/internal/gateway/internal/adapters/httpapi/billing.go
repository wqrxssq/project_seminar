package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/billinggrpc"
)

func (s *Server) GetEntitlement(ctx context.Context, _ GetEntitlementRequestObject) (GetEntitlementResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return GetEntitlement401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	got, err := s.billing.GetEntitlement(ctx, userID)
	if err != nil {
		return nil, err
	}
	dto, err := toEntitlementDTO(got)
	if err != nil {
		return nil, err
	}
	return GetEntitlement200JSONResponse(dto), nil
}

func (s *Server) SubmitPurchase(ctx context.Context, req SubmitPurchaseRequestObject) (SubmitPurchaseResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return SubmitPurchase401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	store, receipt := "", ""
	if req.Body != nil {
		store = string(req.Body.Store)
		receipt = req.Body.Receipt
	}
	got, err := s.billing.SubmitPurchase(ctx, userID, store, receipt)
	if errors.Is(err, billinggrpc.ErrInvalidArgument) {
		return SubmitPurchase400JSONResponse{BadRequestJSONResponse: badRequest("invalid purchase")}, nil
	}
	if errors.Is(err, billinggrpc.ErrTenantCannotPurchase) {
		return SubmitPurchase403JSONResponse{ForbiddenJSONResponse: forbidden("tenant_cannot_purchase", "tenant cannot purchase")}, nil
	}
	if errors.Is(err, billinggrpc.ErrReceiptUsed) {
		return SubmitPurchase409JSONResponse{ConflictJSONResponse: conflict("receipt already used")}, nil
	}
	if errors.Is(err, billinggrpc.ErrStoreUnavailable) {
		return SubmitPurchase503JSONResponse{UnavailableJSONResponse: unavailable("store unavailable")}, nil
	}
	if err != nil {
		return nil, err
	}
	dto, err := toEntitlementDTO(got)
	if err != nil {
		return nil, err
	}
	return SubmitPurchase200JSONResponse(dto), nil
}

func (s *Server) ReceiveAppStoreNotification(ctx context.Context, req ReceiveAppStoreNotificationRequestObject) (ReceiveAppStoreNotificationResponseObject, error) {
	if req.Body == nil || req.Body.SignedPayload == "" {
		return ReceiveAppStoreNotification400JSONResponse{BadRequestJSONResponse: badRequest("invalid notification")}, nil
	}
	payload, err := marshalNotifyBody(req.Body)
	if err != nil {
		return nil, err
	}
	err = s.billing.ApplyStoreNotification(ctx, "app_store", payload, notifySecret(req.Params.XStoreNotifySecret), notifyAuth(req.Params.Authorization))
	if errors.Is(err, billinggrpc.ErrNotifyUnauthorized) {
		return ReceiveAppStoreNotification401JSONResponse{UnauthorizedJSONResponse: unauthorized("invalid store notification")}, nil
	}
	if errors.Is(err, billinggrpc.ErrInvalidArgument) {
		return ReceiveAppStoreNotification400JSONResponse{BadRequestJSONResponse: badRequest("invalid notification")}, nil
	}
	if errors.Is(err, billinggrpc.ErrStoreUnavailable) {
		return ReceiveAppStoreNotification503JSONResponse{UnavailableJSONResponse: unavailable("store unavailable")}, nil
	}
	if err != nil {
		return nil, err
	}
	return ReceiveAppStoreNotification204Response{}, nil
}

func (s *Server) ReceiveGooglePlayNotification(ctx context.Context, req ReceiveGooglePlayNotificationRequestObject) (ReceiveGooglePlayNotificationResponseObject, error) {
	if req.Body == nil || req.Body.Message.Data == "" || req.Body.Message.MessageId == "" {
		return ReceiveGooglePlayNotification400JSONResponse{BadRequestJSONResponse: badRequest("invalid notification")}, nil
	}
	payload, err := marshalNotifyBody(req.Body)
	if err != nil {
		return nil, err
	}
	err = s.billing.ApplyStoreNotification(ctx, "google_play", payload, notifySecret(req.Params.XStoreNotifySecret), notifyAuth(req.Params.Authorization))
	if errors.Is(err, billinggrpc.ErrNotifyUnauthorized) {
		return ReceiveGooglePlayNotification401JSONResponse{UnauthorizedJSONResponse: unauthorized("invalid store notification")}, nil
	}
	if errors.Is(err, billinggrpc.ErrInvalidArgument) {
		return ReceiveGooglePlayNotification400JSONResponse{BadRequestJSONResponse: badRequest("invalid notification")}, nil
	}
	if errors.Is(err, billinggrpc.ErrStoreUnavailable) {
		return ReceiveGooglePlayNotification503JSONResponse{UnavailableJSONResponse: unavailable("store unavailable")}, nil
	}
	if err != nil {
		return nil, err
	}
	return ReceiveGooglePlayNotification204Response{}, nil
}

func toEntitlementDTO(got billinggrpc.Entitlement) (Entitlement, error) {
	price := got.MonthlyPriceRUB
	dto := Entitlement{
		Plan:            EntitlementPlan(got.Plan),
		ApartmentLimit:  EntitlementApartmentLimit(got.ApartmentLimit),
		MonthlyPriceRub: &price,
	}
	if got.ExpiresAt != "" {
		expires, err := time.Parse(time.RFC3339, got.ExpiresAt)
		if err != nil {
			return Entitlement{}, fmt.Errorf("parse entitlement expiry: %w", err)
		}
		dto.ExpiresAt = &expires
	}
	return dto, nil
}

func marshalNotifyBody(body any) ([]byte, error) {
	if body == nil {
		return nil, errors.New("missing body")
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal notification: %w", err)
	}
	return payload, nil
}

func notifySecret(raw *StoreNotifySecret) string {
	if raw == nil {
		return ""
	}
	return *raw
}

func notifyAuth(raw *StoreAuthorization) string {
	if raw == nil {
		return ""
	}
	return *raw
}

func unavailable(msg string) UnavailableJSONResponse {
	var e UnavailableJSONResponse
	e.Error.Code = "unavailable"
	e.Error.Message = msg
	return e
}
