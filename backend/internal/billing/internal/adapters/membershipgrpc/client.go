// Package membershipgrpc calls membership.v1 so billing can enforce NFR-8.
package membershipgrpc

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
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

func (c *Client) ListUserApartments(ctx context.Context, userID domain.UserID) ([]domain.Occupancy, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.ListUserApartments(ctx, &membershipv1.ListUserApartmentsRequest{UserId: string(userID)})
	if err != nil {
		return nil, fmt.Errorf("membership rpc: %w", err)
	}
	out := make([]domain.Occupancy, 0, len(resp.GetMemberships()))
	for _, row := range resp.GetMemberships() {
		apartmentID, err := domain.ParseApartmentID(row.GetApartmentId())
		if err != nil {
			return nil, fmt.Errorf("list memberships: %w", err)
		}
		role, err := domain.ParseRole(row.GetRole())
		if err != nil {
			return nil, fmt.Errorf("list memberships: %w", err)
		}
		out = append(out, domain.Occupancy{ApartmentID: apartmentID, Role: role})
	}
	return out, nil
}

func (c *Client) ListMembers(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Member, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.ListMembers(ctx, &membershipv1.ListMembersRequest{ApartmentId: string(apartmentID)})
	if err != nil {
		return nil, fmt.Errorf("membership rpc: %w", err)
	}
	out := make([]domain.Member, 0, len(resp.GetMembers()))
	for _, row := range resp.GetMembers() {
		role, err := domain.ParseRole(row.GetRole())
		if err != nil {
			return nil, fmt.Errorf("list members: %w", err)
		}
		out = append(out, domain.Member{Role: role})
	}
	return out, nil
}
