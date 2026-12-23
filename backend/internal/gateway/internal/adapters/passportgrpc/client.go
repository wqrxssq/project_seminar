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

// Apartment is the passport view returned to the gateway.
type Apartment struct {
	ID      string
	Role    string
	Status  string
	Members []Member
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

func fromProto(apt *passportv1.Apartment) Apartment {
	if apt == nil {
		return Apartment{}
	}
	members := make([]Member, 0, len(apt.GetMembers()))
	for _, m := range apt.GetMembers() {
		members = append(members, Member{UserID: m.GetUserId(), Role: m.GetRole(), Owner: m.GetOwner()})
	}
	return Apartment{
		ID:      apt.GetId(),
		Role:    apt.GetRole(),
		Status:  apt.GetStatus(),
		Members: members,
	}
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
