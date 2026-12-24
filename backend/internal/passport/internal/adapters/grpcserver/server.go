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
	create           *app.CreateApartment
	list             *app.ListApartments
	get              *app.GetApartment
	listActive       *app.ListActiveApartmentIDs
	createRoom       *app.CreateRoom
	updateRoom       *app.UpdateRoom
	createAppliance  *app.CreateAppliance
	updateAppliance  *app.UpdateAppliance
	replaceAppliance *app.ReplaceAppliance
	logger           *slog.Logger
}

func NewServer(
	create *app.CreateApartment,
	list *app.ListApartments,
	get *app.GetApartment,
	listActive *app.ListActiveApartmentIDs,
	createRoom *app.CreateRoom,
	updateRoom *app.UpdateRoom,
	createAppliance *app.CreateAppliance,
	updateAppliance *app.UpdateAppliance,
	replaceAppliance *app.ReplaceAppliance,
	logger *slog.Logger,
) *Server {
	return &Server{
		create:           create,
		list:             list,
		get:              get,
		listActive:       listActive,
		createRoom:       createRoom,
		updateRoom:       updateRoom,
		createAppliance:  createAppliance,
		updateAppliance:  updateAppliance,
		replaceAppliance: replaceAppliance,
		logger:           logger,
	}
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

func (s *Server) ListActiveApartmentIDs(ctx context.Context, _ *passportv1.ListActiveApartmentIDsRequest) (*passportv1.ListActiveApartmentIDsResponse, error) {
	ids, err := s.listActive.Handle(ctx)
	if err != nil {
		return nil, s.mapErr(ctx, "ListActiveApartmentIDs", err)
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, string(id))
	}
	return &passportv1.ListActiveApartmentIDsResponse{ApartmentIds: out}, nil
}

func (s *Server) CreateRoom(ctx context.Context, req *passportv1.CreateRoomRequest) (*passportv1.CreateRoomResponse, error) {
	room, err := s.createRoom.Handle(ctx, req.GetUserId(), req.GetApartmentId(), req.GetName())
	if err != nil {
		return nil, s.mapErr(ctx, "CreateRoom", err)
	}
	return &passportv1.CreateRoomResponse{Room: roomToProto(room)}, nil
}

func (s *Server) UpdateRoom(ctx context.Context, req *passportv1.UpdateRoomRequest) (*passportv1.UpdateRoomResponse, error) {
	room, err := s.updateRoom.Handle(ctx, req.GetUserId(), req.GetApartmentId(), req.GetRoomId(), req.GetName())
	if err != nil {
		return nil, s.mapErr(ctx, "UpdateRoom", err)
	}
	return &passportv1.UpdateRoomResponse{Room: roomToProto(room)}, nil
}

func (s *Server) CreateAppliance(ctx context.Context, req *passportv1.CreateApplianceRequest) (*passportv1.CreateApplianceResponse, error) {
	appliance, err := s.createAppliance.Handle(ctx, req.GetUserId(), req.GetApartmentId(), req.GetName(), req.GetRoomId())
	if err != nil {
		return nil, s.mapErr(ctx, "CreateAppliance", err)
	}
	return &passportv1.CreateApplianceResponse{Appliance: applianceToProto(appliance)}, nil
}

func (s *Server) UpdateAppliance(ctx context.Context, req *passportv1.UpdateApplianceRequest) (*passportv1.UpdateApplianceResponse, error) {
	appliance, err := s.updateAppliance.Handle(ctx, req.GetUserId(), req.GetApartmentId(), req.GetApplianceId(), req.GetName(), req.GetRoomId())
	if err != nil {
		return nil, s.mapErr(ctx, "UpdateAppliance", err)
	}
	return &passportv1.UpdateApplianceResponse{Appliance: applianceToProto(appliance)}, nil
}

func (s *Server) ReplaceAppliance(ctx context.Context, req *passportv1.ReplaceApplianceRequest) (*passportv1.ReplaceApplianceResponse, error) {
	appliance, err := s.replaceAppliance.Handle(ctx, req.GetUserId(), req.GetApartmentId(), req.GetApplianceId(), req.GetName(), req.GetRoomId())
	if err != nil {
		return nil, s.mapErr(ctx, "ReplaceAppliance", err)
	}
	return &passportv1.ReplaceApplianceResponse{Appliance: applianceToProto(appliance)}, nil
}

func (s *Server) mapErr(ctx context.Context, method string, err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidApartmentID),
		errors.Is(err, domain.ErrInvalidUserID),
		errors.Is(err, domain.ErrInvalidRole),
		errors.Is(err, domain.ErrInvalidRoomID),
		errors.Is(err, domain.ErrInvalidApplianceID),
		errors.Is(err, domain.ErrInvalidName):
		return status.Error(codes.InvalidArgument, "invalid argument") //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrNotMember):
		return status.Error(codes.PermissionDenied, "not a member") //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrApartmentLimit):
		return status.Error(codes.ResourceExhausted, "apartment_limit") //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrAlreadyMember):
		return status.Error(codes.AlreadyExists, "conflict") //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrApartmentNotFound),
		errors.Is(err, domain.ErrRoomNotFound),
		errors.Is(err, domain.ErrApplianceNotFound):
		return status.Error(codes.NotFound, "not found") //nolint:wrapcheck // gRPC status must stay a status error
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
	rooms := make([]*passportv1.Room, 0, len(view.Rooms))
	for _, room := range view.Rooms {
		rooms = append(rooms, roomToProto(room))
	}
	appliances := make([]*passportv1.Appliance, 0, len(view.Appliances))
	for _, appliance := range view.Appliances {
		appliances = append(appliances, applianceToProto(appliance))
	}
	return &passportv1.Apartment{
		Id:         string(view.Apartment.ID),
		Role:       string(view.Role),
		Status:     string(view.Apartment.Status),
		Rooms:      rooms,
		Appliances: appliances,
		Members:    members,
	}
}

func roomToProto(room domain.Room) *passportv1.Room {
	return &passportv1.Room{Id: string(room.ID), Name: room.Name}
}

func applianceToProto(appliance domain.Appliance) *passportv1.Appliance {
	out := &passportv1.Appliance{Id: string(appliance.ID), Name: appliance.Name}
	if appliance.RoomID != nil {
		out.RoomId = string(*appliance.RoomID)
	}
	return out
}
