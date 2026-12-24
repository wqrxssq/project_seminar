// Package membershipgrpc calls membership.v1 so media can re-check access.
package membershipgrpc

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	membershipv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/membership/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/domain"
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

func (c *Client) Authorize(ctx context.Context, apartmentID domain.ApartmentID, userID domain.UserID) error {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	_, err := c.api.Authorize(ctx, &membershipv1.AuthorizeRequest{
		ApartmentId: string(apartmentID),
		UserId:      string(userID),
	})
	return mapErr(err)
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
