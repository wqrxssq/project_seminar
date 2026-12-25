// Package membershipgrpc calls membership.v1 so documents can authorize apartment access.
package membershipgrpc

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/domain"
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

func (c *Client) Authorize(ctx context.Context, apartmentID domain.ApartmentID, userID domain.UserID) (app.Access, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.Authorize(ctx, &membershipv1.AuthorizeRequest{
		ApartmentId: string(apartmentID),
		UserId:      string(userID),
	})
	if err != nil {
		return app.Access{}, mapErr(err)
	}
	role, err := domain.ParseRole(resp.GetRole())
	if err != nil {
		return app.Access{}, fmt.Errorf("authorize role: %w", err)
	}
	return app.Access{Role: role, Generation: max(int(resp.GetTenantGeneration()), 1)}, nil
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
