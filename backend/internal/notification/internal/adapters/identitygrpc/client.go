// Package identitygrpc reads device tokens from identity at send time.
package identitygrpc

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"

	identityv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/identity/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/domain"
)

const rpcTimeout = 2 * time.Second

var _ app.Devices = (*Client)(nil)

// Client is an IdentityService client with a per-RPC deadline.
type Client struct {
	api identityv1.IdentityServiceClient
}

func New(conn *grpc.ClientConn) *Client {
	return &Client{api: identityv1.NewIdentityServiceClient(conn)}
}

func (c *Client) ListUserDevices(ctx context.Context, userID domain.UserID) ([]domain.Device, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.ListUserDevices(ctx, &identityv1.ListUserDevicesRequest{UserId: string(userID)})
	if err != nil {
		return nil, fmt.Errorf("identity rpc: %w", err)
	}
	out := make([]domain.Device, 0, len(resp.GetDevices()))
	for _, row := range resp.GetDevices() {
		out = append(out, domain.Device{
			Platform: row.GetPlatform(), PushToken: row.GetPushToken(), Timezone: row.GetTimezone(),
		})
	}
	return out, nil
}
