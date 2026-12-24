// Package passportgrpc asks passport whether an apartment id exists.
package passportgrpc

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/domain"
	passportv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/passport/v1"
)

const rpcTimeout = 2 * time.Second

var (
	_ app.Apartments       = (*Client)(nil)
	_ app.ApartmentCatalog = (*Client)(nil)
)

// Client looks up an apartment after membership has already refused access.
type Client struct {
	api passportv1.PassportServiceClient
}

func New(conn *grpc.ClientConn) *Client {
	return &Client{api: passportv1.NewPassportServiceClient(conn)}
}

func (c *Client) ListActive(ctx context.Context) ([]domain.ApartmentID, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.ListActiveApartmentIDs(ctx, &passportv1.ListActiveApartmentIDsRequest{})
	if err != nil {
		return nil, fmt.Errorf("passport rpc: %w", err)
	}
	out := make([]domain.ApartmentID, 0, len(resp.GetApartmentIds()))
	for _, raw := range resp.GetApartmentIds() {
		id, parseErr := domain.ParseApartmentID(raw)
		if parseErr != nil {
			return nil, fmt.Errorf("passport apartment id: %w", parseErr)
		}
		out = append(out, id)
	}
	return out, nil
}

func (c *Client) Lookup(ctx context.Context, userID domain.UserID, apartmentID domain.ApartmentID) error {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	_, err := c.api.GetApartment(ctx, &passportv1.GetApartmentRequest{
		UserId: string(userID), ApartmentId: string(apartmentID),
	})
	if err == nil {
		return domain.ErrNotMember
	}
	switch status.Code(err) {
	case codes.NotFound:
		return domain.ErrApartmentNotFound
	case codes.PermissionDenied:
		return domain.ErrNotMember
	case codes.DeadlineExceeded:
		return fmt.Errorf("passport rpc: %w", context.DeadlineExceeded)
	case codes.Canceled:
		return fmt.Errorf("passport rpc: %w", context.Canceled)
	default:
		return fmt.Errorf("passport rpc: %w", err)
	}
}
