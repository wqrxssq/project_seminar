package httpapi

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/membershipgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/meteringgrpc"
)

// Same pattern as OpenAPI Month. The generated binder does not check it.
var monthRE = regexp.MustCompile(`^\d{4}-(0[1-9]|1[012])$`)

const (
	roleLandlord    = "landlord"
	roleResident    = "resident"
	statusCommitted = "committed"
	statusConfirmed = "confirmed"
)

func (s *Server) ListLandlordApartments(ctx context.Context, req ListLandlordApartmentsRequestObject) (ListLandlordApartmentsResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return ListLandlordApartments401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	month := s.clock.Now().UTC().Format("2006-01")
	if req.Params.Month != nil && *req.Params.Month != "" {
		month = *req.Params.Month
	}
	if !monthRE.MatchString(month) {
		return ListLandlordApartments400JSONResponse{BadRequestJSONResponse: badRequest("invalid month")}, nil
	}
	rows, err := s.membership.ListUserApartments(ctx, userID)
	if errors.Is(err, membershipgrpc.ErrInvalidArgument) {
		return ListLandlordApartments400JSONResponse{BadRequestJSONResponse: badRequest(err.Error())}, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]LandlordApartment, 0, len(rows))
	for _, row := range rows {
		if row.Role != roleLandlord && row.Role != roleResident {
			continue
		}
		item, assembleErr := s.landlordApartment(ctx, userID, row, month)
		if assembleErr != nil {
			return nil, assembleErr
		}
		out = append(out, item)
	}
	return ListLandlordApartments200JSONResponse{Apartments: out}, nil
}

func (s *Server) landlordApartment(ctx context.Context, userID string, row membershipgrpc.UserApartment, month string) (LandlordApartment, error) {
	apartmentID, err := uuid.Parse(row.ApartmentID)
	if err != nil {
		return LandlordApartment{}, fmt.Errorf("landlord apartment id: %w", err)
	}
	complete, err := s.readingsComplete(ctx, userID, row.ApartmentID, month)
	if err != nil {
		return LandlordApartment{}, err
	}
	payment, err := s.payments.GetPayment(ctx, userID, row.ApartmentID, month)
	if err != nil {
		return LandlordApartment{}, fmt.Errorf("landlord payment %s: %w", row.ApartmentID, err)
	}
	return LandlordApartment{
		ApartmentId:      apartmentID,
		Role:             LandlordApartmentRole(row.Role),
		Month:            month,
		ReadingsComplete: complete,
		PaymentConfirmed: payment.Status == statusConfirmed,
	}, nil
}

func (s *Server) readingsComplete(ctx context.Context, userID, apartmentID, month string) (bool, error) {
	meters, err := s.metering.ListMeters(ctx, userID, apartmentID)
	if err != nil {
		return false, fmt.Errorf("landlord meters %s: %w", apartmentID, err)
	}
	for _, meter := range meters {
		reading, getErr := s.metering.GetReading(ctx, userID, apartmentID, meter.ID, month)
		if errors.Is(getErr, meteringgrpc.ErrNotFound) {
			return false, nil
		}
		if getErr != nil {
			return false, fmt.Errorf("landlord reading %s %s: %w", apartmentID, meter.ID, getErr)
		}
		if reading.Status != statusCommitted {
			return false, nil
		}
	}
	return true, nil
}
