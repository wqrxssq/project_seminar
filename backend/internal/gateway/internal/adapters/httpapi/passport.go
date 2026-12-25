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
		return CreateApartment409JSONResponse{ConflictJSONResponse: conflict("apartment claim conflict")}, nil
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

func (s *Server) CreateRoom(ctx context.Context, req CreateRoomRequestObject) (CreateRoomResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return CreateRoom401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	name := ""
	if req.Body != nil {
		name = req.Body.Name
	}
	room, err := s.passport.CreateRoom(ctx, userID, req.ApartmentId.String(), name)
	if mapped, ok := inventoryErrorCreateRoom(err); ok {
		return mapped, nil
	}
	if err != nil {
		return nil, err
	}
	dto, err := toRoomDTO(room)
	if err != nil {
		return nil, err
	}
	return CreateRoom201JSONResponse(dto), nil
}

func (s *Server) UpdateRoom(ctx context.Context, req UpdateRoomRequestObject) (UpdateRoomResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return UpdateRoom401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	name := ""
	if req.Body != nil {
		name = req.Body.Name
	}
	room, err := s.passport.UpdateRoom(ctx, userID, req.ApartmentId.String(), req.RoomId.String(), name)
	if mapped, ok := inventoryErrorUpdateRoom(err); ok {
		return mapped, nil
	}
	if err != nil {
		return nil, err
	}
	dto, err := toRoomDTO(room)
	if err != nil {
		return nil, err
	}
	return UpdateRoom200JSONResponse(dto), nil
}

func (s *Server) CreateAppliance(ctx context.Context, req CreateApplianceRequestObject) (CreateApplianceResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return CreateAppliance401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	name, roomID := applianceWrite(req.Body)
	appliance, err := s.passport.CreateAppliance(ctx, userID, req.ApartmentId.String(), name, roomID)
	if mapped, ok := inventoryErrorCreateAppliance(err); ok {
		return mapped, nil
	}
	if err != nil {
		return nil, err
	}
	dto, err := toApplianceDTO(appliance)
	if err != nil {
		return nil, err
	}
	return CreateAppliance201JSONResponse(dto), nil
}

func (s *Server) UpdateAppliance(ctx context.Context, req UpdateApplianceRequestObject) (UpdateApplianceResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return UpdateAppliance401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	name, roomID := applianceWrite(req.Body)
	appliance, err := s.passport.UpdateAppliance(ctx, userID, req.ApartmentId.String(), req.ApplianceId.String(), name, roomID)
	if mapped, ok := inventoryErrorUpdateAppliance(err); ok {
		return mapped, nil
	}
	if err != nil {
		return nil, err
	}
	dto, err := toApplianceDTO(appliance)
	if err != nil {
		return nil, err
	}
	return UpdateAppliance200JSONResponse(dto), nil
}

func (s *Server) ReplaceAppliance(ctx context.Context, req ReplaceApplianceRequestObject) (ReplaceApplianceResponseObject, error) {
	userID := UserIDFromContext(ctx)
	if userID == "" {
		return ReplaceAppliance401JSONResponse{UnauthorizedJSONResponse: unauthorized("missing or invalid access token")}, nil
	}
	name, roomID := applianceWrite(req.Body)
	appliance, err := s.passport.ReplaceAppliance(ctx, userID, req.ApartmentId.String(), req.ApplianceId.String(), name, roomID)
	if mapped, ok := inventoryErrorReplaceAppliance(err); ok {
		return mapped, nil
	}
	if err != nil {
		return nil, err
	}
	dto, err := toApplianceDTO(appliance)
	if err != nil {
		return nil, err
	}
	return ReplaceAppliance200JSONResponse(dto), nil
}

func applianceWrite(body *ApplianceWrite) (string, string) {
	if body == nil {
		return "", ""
	}
	roomID := ""
	if body.RoomId != nil {
		roomID = body.RoomId.String()
	}
	return body.Name, roomID
}

func inventoryErrorCreateRoom(err error) (CreateRoomResponseObject, bool) {
	switch {
	case errors.Is(err, passportgrpc.ErrNotMember):
		return CreateRoom403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, true
	case errors.Is(err, passportgrpc.ErrNotFound), errors.Is(err, passportgrpc.ErrApartmentNotFound):
		return CreateRoom404JSONResponse{NotFoundJSONResponse: notFound("not_found", "not found")}, true
	case errors.Is(err, passportgrpc.ErrInvalidArgument):
		return CreateRoom400JSONResponse{BadRequestJSONResponse: badRequest("invalid room")}, true
	default:
		return nil, false
	}
}

func inventoryErrorUpdateRoom(err error) (UpdateRoomResponseObject, bool) {
	switch {
	case errors.Is(err, passportgrpc.ErrNotMember):
		return UpdateRoom403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, true
	case errors.Is(err, passportgrpc.ErrNotFound), errors.Is(err, passportgrpc.ErrApartmentNotFound):
		return UpdateRoom404JSONResponse{NotFoundJSONResponse: notFound("not_found", "not found")}, true
	case errors.Is(err, passportgrpc.ErrInvalidArgument):
		return UpdateRoom400JSONResponse{BadRequestJSONResponse: badRequest("invalid room")}, true
	default:
		return nil, false
	}
}

func inventoryErrorCreateAppliance(err error) (CreateApplianceResponseObject, bool) {
	switch {
	case errors.Is(err, passportgrpc.ErrNotMember):
		return CreateAppliance403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, true
	case errors.Is(err, passportgrpc.ErrNotFound), errors.Is(err, passportgrpc.ErrApartmentNotFound):
		return CreateAppliance404JSONResponse{NotFoundJSONResponse: notFound("not_found", "not found")}, true
	case errors.Is(err, passportgrpc.ErrInvalidArgument):
		return CreateAppliance400JSONResponse{BadRequestJSONResponse: badRequest("invalid appliance")}, true
	default:
		return nil, false
	}
}

func inventoryErrorUpdateAppliance(err error) (UpdateApplianceResponseObject, bool) {
	switch {
	case errors.Is(err, passportgrpc.ErrNotMember):
		return UpdateAppliance403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, true
	case errors.Is(err, passportgrpc.ErrNotFound), errors.Is(err, passportgrpc.ErrApartmentNotFound):
		return UpdateAppliance404JSONResponse{NotFoundJSONResponse: notFound("not_found", "not found")}, true
	case errors.Is(err, passportgrpc.ErrInvalidArgument):
		return UpdateAppliance400JSONResponse{BadRequestJSONResponse: badRequest("invalid appliance")}, true
	default:
		return nil, false
	}
}

func inventoryErrorReplaceAppliance(err error) (ReplaceApplianceResponseObject, bool) {
	switch {
	case errors.Is(err, passportgrpc.ErrNotMember):
		return ReplaceAppliance403JSONResponse{ForbiddenJSONResponse: forbidden("not_a_member", "not a member")}, true
	case errors.Is(err, passportgrpc.ErrNotFound), errors.Is(err, passportgrpc.ErrApartmentNotFound):
		return ReplaceAppliance404JSONResponse{NotFoundJSONResponse: notFound("not_found", "not found")}, true
	case errors.Is(err, passportgrpc.ErrInvalidArgument):
		return ReplaceAppliance400JSONResponse{BadRequestJSONResponse: badRequest("invalid appliance")}, true
	default:
		return nil, false
	}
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
	rooms := make([]Room, 0, len(apt.Rooms))
	for _, room := range apt.Rooms {
		dto, err := toRoomDTO(room)
		if err != nil {
			return Apartment{}, err
		}
		rooms = append(rooms, dto)
	}
	appliances := make([]Appliance, 0, len(apt.Appliances))
	for _, appliance := range apt.Appliances {
		dto, err := toApplianceDTO(appliance)
		if err != nil {
			return Apartment{}, err
		}
		appliances = append(appliances, dto)
	}
	return Apartment{
		Id:         id,
		Role:       ApartmentRole(apt.Role),
		Status:     ApartmentStatus(apt.Status),
		Rooms:      &rooms,
		Appliances: &appliances,
		Members:    &members,
	}, nil
}

func toRoomDTO(room passportgrpc.Room) (Room, error) {
	id, err := uuid.Parse(room.ID)
	if err != nil {
		return Room{}, fmt.Errorf("room id: %w", err)
	}
	return Room{Id: id, Name: room.Name}, nil
}

func toApplianceDTO(appliance passportgrpc.Appliance) (Appliance, error) {
	id, err := uuid.Parse(appliance.ID)
	if err != nil {
		return Appliance{}, fmt.Errorf("appliance id: %w", err)
	}
	out := Appliance{Id: id, Name: appliance.Name}
	if appliance.RoomID != "" {
		roomID, err := uuid.Parse(appliance.RoomID)
		if err != nil {
			return Appliance{}, fmt.Errorf("appliance room id: %w", err)
		}
		out.RoomId = &roomID
	}
	return out, nil
}

func forbidden(code, msg string) ForbiddenJSONResponse {
	var e ForbiddenJSONResponse
	e.Error.Code = code
	e.Error.Message = msg
	return e
}

func conflict(msg string) ConflictJSONResponse {
	var e ConflictJSONResponse
	e.Error.Code = "conflict"
	e.Error.Message = msg
	return e
}
