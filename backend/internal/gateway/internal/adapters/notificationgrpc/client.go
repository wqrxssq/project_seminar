// Package notificationgrpc calls notification.v1.NotificationService.
package notificationgrpc

import (
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	notificationv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/notification/v1"
)

const rpcTimeout = 2 * time.Second

// ErrInvalidArgument is a rejected user id.
var ErrInvalidArgument = errors.New("invalid argument")

// Preferences are the four type switches.
type Preferences struct {
	Readings          bool
	Payments          bool
	Maintenance       bool
	DocumentDeadlines bool
}

// Patch holds omitted-as-nil preference fields.
type Patch struct {
	Readings          *bool
	Payments          *bool
	Maintenance       *bool
	DocumentDeadlines *bool
}

// Client is a NotificationService client with a per-RPC deadline.
type Client struct {
	api notificationv1.NotificationServiceClient
}

func New(conn *grpc.ClientConn) *Client {
	return &Client{api: notificationv1.NewNotificationServiceClient(conn)}
}

func (c *Client) GetPreferences(ctx context.Context, userID string) (Preferences, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.GetPreferences(ctx, &notificationv1.GetPreferencesRequest{UserId: userID})
	if err != nil {
		return Preferences{}, mapErr(err)
	}
	return prefsFrom(resp.GetPreferences()), nil
}

func (c *Client) UpdatePreferences(ctx context.Context, userID string, patch Patch) (Preferences, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.UpdatePreferences(ctx, &notificationv1.UpdatePreferencesRequest{
		UserId: userID, Readings: patch.Readings, Payments: patch.Payments,
		Maintenance: patch.Maintenance, DocumentDeadlines: patch.DocumentDeadlines,
	})
	if err != nil {
		return Preferences{}, mapErr(err)
	}
	return prefsFrom(resp.GetPreferences()), nil
}

func prefsFrom(row *notificationv1.Preferences) Preferences {
	if row == nil {
		return Preferences{}
	}
	return Preferences{
		Readings: row.GetReadings(), Payments: row.GetPayments(),
		Maintenance: row.GetMaintenance(), DocumentDeadlines: row.GetDocumentDeadlines(),
	}
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	st, ok := status.FromError(err)
	if !ok {
		return fmt.Errorf("notification rpc: %w", err)
	}
	switch st.Code() {
	case codes.InvalidArgument:
		return fmt.Errorf("%w: %s", ErrInvalidArgument, st.Message())
	case codes.DeadlineExceeded:
		return fmt.Errorf("notification rpc: %w", context.DeadlineExceeded)
	case codes.Canceled:
		return fmt.Errorf("notification rpc: %w", context.Canceled)
	default:
		return fmt.Errorf("notification rpc: %w", err)
	}
}
