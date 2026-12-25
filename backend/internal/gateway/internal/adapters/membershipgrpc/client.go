// Package membershipgrpc calls membership.v1.MembershipService.
package membershipgrpc

import (
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	membershipv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/membership/v1"
)

const rpcTimeout = 2 * time.Second

var (
	// ErrNotMember is returned when the caller has no role in the apartment.
	ErrNotMember = errors.New("not a member")
	// ErrNotOwner is returned when the caller is not the side owner.
	ErrNotOwner = errors.New("not the owner")
	// ErrWrongSide is returned when the target is not a co-member of the caller side.
	ErrWrongSide = errors.New("wrong side")
	// ErrPremiumRequired is returned when a same-side join needs Premium.
	ErrPremiumRequired = errors.New("premium required")
	// ErrInviteExpired is returned when the invite is older than 7x24 hours.
	ErrInviteExpired = errors.New("invite expired")
	// ErrInviteNotFound is returned when the invite code is unknown.
	ErrInviteNotFound = errors.New("invite not found")
	// ErrInvalidArgument is a rejected id, kind, or code.
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrConflict is a rejected membership change.
	ErrConflict = errors.New("conflict")
)

// Invite is the create-invite result returned to the gateway.
type Invite struct {
	Code      string
	Kind      string
	ExpiresAt time.Time
}

// InvitePreview is the apartment identity shown before accept.
type InvitePreview struct {
	ApartmentID string
	Role        string
	Kind        string
	ExpiresAt   time.Time
}

// AcceptResult is the membership written by AcceptInvite.
type AcceptResult struct {
	ApartmentID string
	Role        string
	Owner       bool
}

// UserApartment is one apartment the caller belongs to.
type UserApartment struct {
	ApartmentID string
	Role        string
	Owner       bool
}

// Client is a MembershipService client with a per-RPC deadline.
type Client struct {
	api membershipv1.MembershipServiceClient
}

func New(conn *grpc.ClientConn) *Client {
	return &Client{api: membershipv1.NewMembershipServiceClient(conn)}
}

func (c *Client) CreateInvite(ctx context.Context, apartmentID, userID, kind string) (Invite, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.CreateInvite(ctx, &membershipv1.CreateInviteRequest{
		ApartmentId: apartmentID,
		UserId:      userID,
		Kind:        kind,
	})
	if err != nil {
		return Invite{}, mapErr(err)
	}
	expires, err := parseInviteExpiry(resp.GetExpiresAt())
	if err != nil {
		return Invite{}, err
	}
	return Invite{Code: resp.GetCode(), Kind: resp.GetKind(), ExpiresAt: expires}, nil
}

func parseInviteExpiry(raw string) (time.Time, error) {
	expires, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		expires, err = time.Parse(time.RFC3339, raw)
		if err != nil {
			return time.Time{}, fmt.Errorf("invite expires_at: %w", err)
		}
	}
	return expires, nil
}

func (c *Client) PreviewInvite(ctx context.Context, code, userID string) (InvitePreview, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.PreviewInvite(ctx, &membershipv1.PreviewInviteRequest{Code: code, UserId: userID})
	if err != nil {
		return InvitePreview{}, mapErr(err)
	}
	expires, err := parseInviteExpiry(resp.GetExpiresAt())
	if err != nil {
		return InvitePreview{}, err
	}
	return InvitePreview{
		ApartmentID: resp.GetApartmentId(),
		Role:        resp.GetRole(),
		Kind:        resp.GetKind(),
		ExpiresAt:   expires,
	}, nil
}

func (c *Client) AcceptInvite(ctx context.Context, code, userID string) (AcceptResult, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.AcceptInvite(ctx, &membershipv1.AcceptInviteRequest{Code: code, UserId: userID})
	if err != nil {
		return AcceptResult{}, mapErr(err)
	}
	return AcceptResult{ApartmentID: resp.GetApartmentId(), Role: resp.GetRole(), Owner: resp.GetOwner()}, nil
}

func (c *Client) TransferOwnership(ctx context.Context, apartmentID, userID, newOwnerID string) error {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	_, err := c.api.TransferOwnership(ctx, &membershipv1.TransferOwnershipRequest{
		ApartmentId: apartmentID,
		UserId:      userID,
		NewOwnerId:  newOwnerID,
	})
	return mapErr(err)
}

func (c *Client) RemoveMember(ctx context.Context, apartmentID, userID, memberID string) error {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	_, err := c.api.RemoveMember(ctx, &membershipv1.RemoveMemberRequest{
		ApartmentId: apartmentID,
		UserId:      userID,
		MemberId:    memberID,
	})
	return mapErr(err)
}

func (c *Client) ListUserApartments(ctx context.Context, userID string) ([]UserApartment, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.ListUserApartments(ctx, &membershipv1.ListUserApartmentsRequest{UserId: userID})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]UserApartment, 0, len(resp.GetMemberships()))
	for _, row := range resp.GetMemberships() {
		out = append(out, UserApartment{
			ApartmentID: row.GetApartmentId(),
			Role:        row.GetRole(),
			Owner:       row.GetOwner(),
		})
	}
	return out, nil
}

func (c *Client) CloseTenantSide(ctx context.Context, apartmentID, userID string) error {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	_, err := c.api.CloseTenantSide(ctx, &membershipv1.CloseTenantSideRequest{
		ApartmentId: apartmentID,
		UserId:      userID,
	})
	return mapErr(err)
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	st, ok := status.FromError(err)
	if !ok {
		return fmt.Errorf("membership rpc: %w", err)
	}
	switch st.Code() {
	case codes.PermissionDenied:
		switch st.Message() {
		case "not_owner":
			return ErrNotOwner
		case "wrong_side":
			return ErrWrongSide
		default:
			return ErrNotMember
		}
	case codes.FailedPrecondition:
		switch st.Message() {
		case "premium_required":
			return ErrPremiumRequired
		case "invite_expired":
			return ErrInviteExpired
		default:
			return fmt.Errorf("membership rpc: %w", err)
		}
	case codes.NotFound:
		return ErrInviteNotFound
	case codes.InvalidArgument:
		return ErrInvalidArgument
	case codes.AlreadyExists:
		return ErrConflict
	case codes.DeadlineExceeded:
		return fmt.Errorf("membership rpc: %w", context.DeadlineExceeded)
	case codes.Canceled:
		return fmt.Errorf("membership rpc: %w", context.Canceled)
	default:
		return fmt.Errorf("membership rpc: %w", err)
	}
}
