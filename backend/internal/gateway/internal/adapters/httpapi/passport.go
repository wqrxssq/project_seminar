package httpapi

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/passportgrpc"
)

func (s *Server) ListApartments(ctx context.Context, _ ListApartmentsRequestObject) (ListApartmentsResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return ListApartments401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	rows, err := s.passport.ListApartments(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]Apartment, 0, len(rows))
	for _, row := range rows {
		dto, err := toApartmentDTO(row)
		if err != nil {
			return nil, err
		}
		out = append(out, dto)
	}
	return ListApartments200JSONResponse{Apartments: out}, nil
}

func (s *Server) CreateApartment(ctx context.Context, req CreateApartmentRequestObject) (CreateApartmentResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return CreateApartment401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	role := ""
	if req.Body != nil {
		role = string(req.Body.Role)
	}
	apt, err := s.passport.CreateApartment(ctx, userID, role)
	if errors.Is(err, passportgrpc.ErrApartmentLimit) {
		return CreateApartment403JSONResponse{ForbiddenJSONResponse: forbidden("apartment_limit", "apartment limit reached")}, nil
	}
	if errors.Is(err, passportgrpc.ErrInvalidArgument) {
		return CreateApartment400JSONResponse{BadRequestJSONResponse: badRequest("invalid role")}, nil
	}
	if errors.Is(err, passportgrpc.ErrConflict) {
		return CreateApartment409JSONResponse{ConflictJSONResponse: conflict("conflict", "apartment claim conflict")}, nil
	}
	if err != nil {
		return nil, err
	}
	dto, err := toApartmentDTO(apt)
	if err != nil {
		return nil, err
	}
	return CreateApartment201JSONResponse(dto), nil
}

func (s *Server) GetApartment(ctx context.Context, req GetApartmentRequestObject) (GetApartmentResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return GetApartment401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	apt, err := s.passport.GetApartment(ctx, userID, req.ApartmentId.String())
	if errors.Is(err, passportgrpc.ErrNotMember) {
		return GetApartment403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, nil
	}
	if errors.Is(err, passportgrpc.ErrApartmentNotFound) {
		return GetApartment404JSONResponse{NotFoundJSONResponse: notFound("not_found", "apartment not found")}, nil
	}
	if errors.Is(err, passportgrpc.ErrInvalidArgument) {
		return GetApartment400JSONResponse{BadRequestJSONResponse: badRequest("invalid apartment id")}, nil
	}
	if err != nil {
		return nil, err
	}
	dto, err := toApartmentDTO(apt)
	if err != nil {
		return nil, err
	}
	return GetApartment200JSONResponse(dto), nil
}

func toApartmentDTO(apt passportgrpc.Apartment) (Apartment, error) {
	id, err := uuid.Parse(apt.ID)
	if err != nil {
		return Apartment{}, fmt.Errorf("apartment id: %w", err)
	}
	members := make([]struct {
		Owner  bool                 `json:"owner"`
		Role   ApartmentMembersRole `json:"role"`
		UserId UUID                 `json:"user_id"`
	}, 0, len(apt.Members))
	for _, m := range apt.Members {
		uid, err := uuid.Parse(m.UserID)
		if err != nil {
			return Apartment{}, fmt.Errorf("member id: %w", err)
		}
		members = append(members, struct {
			Owner  bool                 `json:"owner"`
			Role   ApartmentMembersRole `json:"role"`
			UserId UUID                 `json:"user_id"`
		}{Owner: m.Owner, Role: ApartmentMembersRole(m.Role), UserId: uid})
	}
	rooms := []Room{}
	appliances := []Appliance{}
	return Apartment{
		Id:         id,
		Role:       ApartmentRole(apt.Role),
		Status:     ApartmentStatus(apt.Status),
		Rooms:      &rooms,
		Appliances: &appliances,
		Members:    &members,
	}, nil
}

func forbidden(code, msg string) ForbiddenJSONResponse {
	var e ForbiddenJSONResponse
	e.Error.Code = code
	e.Error.Message = msg
	return e
}

func conflict(code, msg string) ConflictJSONResponse {
	var e ConflictJSONResponse
	e.Error.Code = code
	e.Error.Message = msg
	return e
}
