// Package documentsgrpc asks documents whether a caller may download an object.
package documentsgrpc

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	documentsv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/documents/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/domain"
)

const rpcTimeout = 2 * time.Second

var _ app.Documents = (*Client)(nil)

// Client is a DocumentsService client with a per-RPC deadline.
type Client struct {
	api documentsv1.DocumentsServiceClient
}

func New(conn *grpc.ClientConn) *Client {
	return &Client{api: documentsv1.NewDocumentsServiceClient(conn)}
}

func (c *Client) AuthorizeDownload(ctx context.Context, userID domain.UserID, objectID domain.ObjectID) error {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	_, err := c.api.AuthorizeDownload(ctx, &documentsv1.AuthorizeDownloadRequest{
		UserId: string(userID), ObjectId: string(objectID),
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
	case codes.NotFound:
		return domain.ErrObjectNotFound
	case codes.DeadlineExceeded:
		return fmt.Errorf("documents rpc: %w", context.DeadlineExceeded)
	case codes.Canceled:
		return fmt.Errorf("documents rpc: %w", context.Canceled)
	default:
		return fmt.Errorf("documents rpc: %w", err)
	}
}
