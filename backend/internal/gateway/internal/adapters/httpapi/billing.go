package httpapi

import (
	"context"
	"errors"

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
	return GetEntitlement200JSONResponse(toEntitlementDTO(got)), nil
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
	return SubmitPurchase200JSONResponse(toEntitlementDTO(got)), nil
}

func toEntitlementDTO(got billinggrpc.Entitlement) Entitlement {
	price := got.MonthlyPriceRUB
	return Entitlement{
		Plan:            EntitlementPlan(got.Plan),
		ApartmentLimit:  EntitlementApartmentLimit(got.ApartmentLimit),
		MonthlyPriceRub: &price,
	}
}

func unavailable(msg string) UnavailableJSONResponse {
	var e UnavailableJSONResponse
	e.Error.Code = "unavailable"
	e.Error.Message = msg
	return e
}
