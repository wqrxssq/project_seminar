// Package billinggrpc calls billing.v1.BillingService for the apartment cap.
package billinggrpc

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"

	billingv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/billing/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

const rpcTimeout = 2 * time.Second

var _ app.Entitlements = (*Client)(nil)

// Client is a BillingService client with a per-RPC deadline.
type Client struct {
	api billingv1.BillingServiceClient
}

func New(conn *grpc.ClientConn) *Client {
	return &Client{api: billingv1.NewBillingServiceClient(conn)}
}

func (c *Client) ApartmentLimit(ctx context.Context, userID domain.UserID) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.ApartmentLimit(ctx, &billingv1.ApartmentLimitRequest{UserId: string(userID)})
	if err != nil {
		return 0, fmt.Errorf("billing rpc: %w", err)
	}
	return int(resp.GetApartmentLimit()), nil
}
