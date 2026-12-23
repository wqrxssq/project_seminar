// Package billinggrpc calls billing.v1.BillingService for Premium checks.
package billinggrpc

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"

	billingv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/billing/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

const rpcTimeout = 2 * time.Second

var _ app.Premium = (*Client)(nil)

// Client is a BillingService client with a per-RPC deadline.
type Client struct {
	api billingv1.BillingServiceClient
}

func New(conn *grpc.ClientConn) *Client {
	return &Client{api: billingv1.NewBillingServiceClient(conn)}
}

func (c *Client) HasPremium(ctx context.Context, userID domain.UserID) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.HasPremium(ctx, &billingv1.HasPremiumRequest{UserId: string(userID)})
	if err != nil {
		return false, fmt.Errorf("billing rpc: %w", err)
	}
	return resp.GetPremium(), nil
}
