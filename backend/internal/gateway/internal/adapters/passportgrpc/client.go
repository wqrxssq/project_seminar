// Package passportgrpc calls passport.v1.PassportService.
package passportgrpc

import (
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	passportv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/passport/v1"
)

const rpcTimeout = 2 * time.Second

var (
	// ErrNotMember is returned when the caller has no role in the apartment.
	ErrNotMember = errors.New("not a member")
	// ErrApartmentNotFound is returned when the apartment id is unknown.
	ErrApartmentNotFound = errors.New("apartment not found")
	// ErrNotFound is returned when a room or appliance id is unknown.
	ErrNotFound = errors.New("not found")
	// ErrApartmentLimit is returned when the caller cannot take another apartment.
	ErrApartmentLimit = errors.New("apartment limit reached")
	// ErrInvalidArgument is a rejected id or role.
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrConflict is a rejected claim that membership already recorded differently.
	ErrConflict = errors.New("conflict")
)

// Member is one person on the apartment as returned by passport.
type Member struct {
	UserID string
	Role   string
	Owner  bool
}

// Room is one named space of the apartment.
type Room struct {
	ID   string
	Name string
}

// Appliance is bound to a room or sits on the apartment when RoomID is empty.
type Appliance struct {
	ID     string
	Name   string
	RoomID string
}

// Apartment is the passport view returned to the gateway.
type Apartment struct {
	ID         string
	Role       string
	Status     string
	Rooms      []Room
	Appliances []Appliance
	Members    []Member
}

// Client is a PassportService client with a per-RPC deadline.
type Client struct {
	api passportv1.PassportServiceClient
}

func New(conn *grpc.ClientConn) *Client {
	return &Client{api: passportv1.NewPassportServiceClient(conn)}
}

func (c *Client) CreateApartment(ctx context.Context, userID, role string) (Apartment, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.CreateApartment(ctx, &passportv1.CreateApartmentRequest{UserId: userID, Role: role})
	if err != nil {
		return Apartment{}, mapErr(err)
	}
	return fromProto(resp.GetApartment()), nil
}

func (c *Client) ListApartments(ctx context.Context, userID string) ([]Apartment, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.ListApartments(ctx, &passportv1.ListApartmentsRequest{UserId: userID})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]Apartment, 0, len(resp.GetApartments()))
	for _, apt := range resp.GetApartments() {
		out = append(out, fromProto(apt))
	}
	return out, nil
}

func (c *Client) GetApartment(ctx context.Context, userID, apartmentID string) (Apartment, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.GetApartment(ctx, &passportv1.GetApartmentRequest{UserId: userID, ApartmentId: apartmentID})
	if err != nil {
		return Apartment{}, mapErr(err)
	}
	return fromProto(resp.GetApartment()), nil
}

func (c *Client) CreateRoom(ctx context.Context, userID, apartmentID, name string) (Room, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.CreateRoom(ctx, &passportv1.CreateRoomRequest{
		UserId:      userID,
		ApartmentId: apartmentID,
		Name:        name,
	})
	if err != nil {
		return Room{}, mapInventoryErr(err)
	}
	return roomFromProto(resp.GetRoom()), nil
}

func (c *Client) UpdateRoom(ctx context.Context, userID, apartmentID, roomID, name string) (Room, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.UpdateRoom(ctx, &passportv1.UpdateRoomRequest{
		UserId:      userID,
		ApartmentId: apartmentID,
		RoomId:      roomID,
		Name:        name,
	})
	if err != nil {
		return Room{}, mapInventoryErr(err)
	}
	return roomFromProto(resp.GetRoom()), nil
}

func (c *Client) CreateAppliance(ctx context.Context, userID, apartmentID, name, roomID string) (Appliance, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.CreateAppliance(ctx, &passportv1.CreateApplianceRequest{
		UserId:      userID,
		ApartmentId: apartmentID,
		Name:        name,
		RoomId:      roomID,
	})
	if err != nil {
		return Appliance{}, mapInventoryErr(err)
	}
	return applianceFromProto(resp.GetAppliance()), nil
}

func (c *Client) UpdateAppliance(ctx context.Context, userID, apartmentID, applianceID, name, roomID string) (Appliance, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.UpdateAppliance(ctx, &passportv1.UpdateApplianceRequest{
		UserId:      userID,
		ApartmentId: apartmentID,
		ApplianceId: applianceID,
		Name:        name,
		RoomId:      roomID,
	})
	if err != nil {
		return Appliance{}, mapInventoryErr(err)
	}
	return applianceFromProto(resp.GetAppliance()), nil
}

func (c *Client) ReplaceAppliance(ctx context.Context, userID, apartmentID, applianceID, name, roomID string) (Appliance, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.ReplaceAppliance(ctx, &passportv1.ReplaceApplianceRequest{
		UserId:      userID,
		ApartmentId: apartmentID,
		ApplianceId: applianceID,
		Name:        name,
		RoomId:      roomID,
	})
	if err != nil {
		return Appliance{}, mapInventoryErr(err)
	}
	return applianceFromProto(resp.GetAppliance()), nil
}

func fromProto(apt *passportv1.Apartment) Apartment {
	if apt == nil {
		return Apartment{}
	}
	members := make([]Member, 0, len(apt.GetMembers()))
	for _, m := range apt.GetMembers() {
		members = append(members, Member{UserID: m.GetUserId(), Role: m.GetRole(), Owner: m.GetOwner()})
	}
	rooms := make([]Room, 0, len(apt.GetRooms()))
	for _, room := range apt.GetRooms() {
		rooms = append(rooms, roomFromProto(room))
	}
	appliances := make([]Appliance, 0, len(apt.GetAppliances()))
	for _, appliance := range apt.GetAppliances() {
		appliances = append(appliances, applianceFromProto(appliance))
	}
	return Apartment{
		ID:         apt.GetId(),
		Role:       apt.GetRole(),
		Status:     apt.GetStatus(),
		Rooms:      rooms,
		Appliances: appliances,
		Members:    members,
	}
}

func roomFromProto(room *passportv1.Room) Room {
	if room == nil {
		return Room{}
	}
	return Room{ID: room.GetId(), Name: room.GetName()}
}

func applianceFromProto(appliance *passportv1.Appliance) Appliance {
	if appliance == nil {
		return Appliance{}
	}
	return Appliance{ID: appliance.GetId(), Name: appliance.GetName(), RoomID: appliance.GetRoomId()}
}

func mapInventoryErr(err error) error {
	mapped := mapErr(err)
	if errors.Is(mapped, ErrApartmentNotFound) {
		return ErrNotFound
	}
	return mapped
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	switch status.Code(err) {
	case codes.PermissionDenied:
		return ErrNotMember
	case codes.NotFound:
		return ErrApartmentNotFound
	case codes.ResourceExhausted:
		return ErrApartmentLimit
	case codes.InvalidArgument:
		return ErrInvalidArgument
	case codes.AlreadyExists:
		return ErrConflict
	default:
		return fmt.Errorf("passport rpc: %w", err)
	}
}
