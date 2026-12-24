// Package historygrpc calls history.v1.HistoryService.
package historygrpc

import (
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	historyv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/history/v1"
)

const rpcTimeout = 2 * time.Second

var (
	// ErrNotMember is returned when the caller has no role in the apartment.
	ErrNotMember = errors.New("not a member")
	// ErrPremiumRequired is returned when the feed is hidden on the base plan.
	ErrPremiumRequired = errors.New("premium required")
	// ErrInvalidArgument is a rejected id.
	ErrInvalidArgument = errors.New("invalid argument")
)

// Entry is one stored history row.
type Entry struct {
	ID   string
	Kind string
	At   string
	Text string
}

// Client is a HistoryService client with a per-RPC deadline.
type Client struct {
	api historyv1.HistoryServiceClient
}

func New(conn *grpc.ClientConn) *Client {
	return &Client{api: historyv1.NewHistoryServiceClient(conn)}
}

func (c *Client) ListHistory(ctx context.Context, userID, apartmentID string) ([]Entry, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.ListHistory(ctx, &historyv1.ListHistoryRequest{
		UserId: userID, ApartmentId: apartmentID,
	})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]Entry, 0, len(resp.GetEntries()))
	for _, row := range resp.GetEntries() {
		out = append(out, Entry{ID: row.GetId(), Kind: row.GetKind(), At: row.GetAt(), Text: row.GetText()})
	}
	return out, nil
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	st, ok := status.FromError(err)
	if !ok {
		return fmt.Errorf("history rpc: %w", err)
	}
	switch st.Code() {
	case codes.InvalidArgument:
		return fmt.Errorf("%w: %s", ErrInvalidArgument, st.Message())
	case codes.PermissionDenied:
		return ErrNotMember
	case codes.FailedPrecondition:
		return ErrPremiumRequired
	case codes.DeadlineExceeded:
		return fmt.Errorf("history rpc: %w", context.DeadlineExceeded)
	case codes.Canceled:
		return fmt.Errorf("history rpc: %w", context.Canceled)
	default:
		return fmt.Errorf("history rpc: %w", err)
	}
}
