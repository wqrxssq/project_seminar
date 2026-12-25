// Package membershipgrpc calls membership.v1 so calendar can authorize and list members.
package membershipgrpc

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/domain"
	membershipv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/membership/v1"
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

func (c *Client) ListMembers(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Member, int, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.ListMembers(ctx, &membershipv1.ListMembersRequest{ApartmentId: string(apartmentID)})
	if err != nil {
		return nil, 0, mapErr(err)
	}
	out := make([]domain.Member, 0, len(resp.GetMembers()))
	for _, row := range resp.GetMembers() {
		role, err := domain.ParseRole(row.GetRole())
		if err != nil {
			return nil, 0, fmt.Errorf("list members: %w", err)
		}
		out = append(out, domain.Member{UserID: domain.UserID(row.GetUserId()), Role: role})
	}
	return out, max(int(resp.GetTenantGeneration()), 1), nil
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	switch status.Code(err) {
	case codes.PermissionDenied:
		return domain.ErrNotMember
	case codes.DeadlineExceeded:
		return fmt.Errorf("membership rpc: %w", context.DeadlineExceeded)
	case codes.Canceled:
		return fmt.Errorf("membership rpc: %w", context.Canceled)
	default:
		return fmt.Errorf("membership rpc: %w", err)
	}
}
