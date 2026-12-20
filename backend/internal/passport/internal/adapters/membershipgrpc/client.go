// Package membershipgrpc calls membership.v1.MembershipService.
package membershipgrpc

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	membershipv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/membership/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

const rpcTimeout = 2 * time.Second

var _ app.Membership = (*Client)(nil)

// Client is a MembershipService client with a per-RPC deadline.
type Client struct {
	api membershipv1.MembershipServiceClient
}

func New(conn *grpc.ClientConn) *Client {
	return &Client{api: membershipv1.NewMembershipServiceClient(conn)}
}

func (c *Client) ClaimOwner(ctx context.Context, apartmentID domain.ApartmentID, userID domain.UserID, role domain.Role, limit int) error {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	_, err := c.api.ClaimOwner(ctx, &membershipv1.ClaimOwnerRequest{
		ApartmentId:    string(apartmentID),
		UserId:         string(userID),
		Role:           string(role),
		ApartmentLimit: int32(limit), //nolint:gosec // stub limit fits in int32
	})
	return mapErr(err)
}

func (c *Client) Authorize(ctx context.Context, apartmentID domain.ApartmentID, userID domain.UserID) (domain.Role, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.Authorize(ctx, &membershipv1.AuthorizeRequest{
		ApartmentId: string(apartmentID),
		UserId:      string(userID),
	})
	if err != nil {
		return "", mapErr(err)
	}
	role, err := domain.ParseRole(resp.GetRole())
	if err != nil {
		return "", fmt.Errorf("authorize role: %w", err)
	}
	return role, nil
}

func (c *Client) ListUserApartments(ctx context.Context, userID domain.UserID) ([]app.UserApartment, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.ListUserApartments(ctx, &membershipv1.ListUserApartmentsRequest{UserId: string(userID)})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]app.UserApartment, 0, len(resp.GetMemberships()))
	for _, row := range resp.GetMemberships() {
		id, err := domain.ParseApartmentID(row.GetApartmentId())
		if err != nil {
			return nil, fmt.Errorf("list memberships: %w", err)
		}
		role, err := domain.ParseRole(row.GetRole())
		if err != nil {
			return nil, fmt.Errorf("list memberships: %w", err)
		}
		out = append(out, app.UserApartment{ApartmentID: id, Role: role})
	}
	return out, nil
}

func (c *Client) ListMembers(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Member, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.ListMembers(ctx, &membershipv1.ListMembersRequest{ApartmentId: string(apartmentID)})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]domain.Member, 0, len(resp.GetMembers()))
	for _, row := range resp.GetMembers() {
		uid, err := domain.ParseUserID(row.GetUserId())
		if err != nil {
			return nil, fmt.Errorf("list members: %w", err)
		}
		role, err := domain.ParseRole(row.GetRole())
		if err != nil {
			return nil, fmt.Errorf("list members: %w", err)
		}
		out = append(out, domain.Member{UserID: uid, Role: role, Owner: row.GetOwner()})
	}
	return out, nil
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	switch status.Code(err) {
	case codes.PermissionDenied:
		return domain.ErrNotMember
	case codes.ResourceExhausted:
		return domain.ErrApartmentLimit
	case codes.InvalidArgument:
		return domain.ErrInvalidRole
	case codes.AlreadyExists:
		return domain.ErrAlreadyMember
	case codes.DeadlineExceeded:
		return fmt.Errorf("membership rpc: %w", context.DeadlineExceeded)
	case codes.Canceled:
		return fmt.Errorf("membership rpc: %w", context.Canceled)
	default:
		return fmt.Errorf("membership rpc: %w", err)
	}
}
