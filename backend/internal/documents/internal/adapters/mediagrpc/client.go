// Package mediagrpc calls media.v1 to reserve a document file.
package mediagrpc

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/domain"
	mediav1 "github.com/wqrxssq/project_seminar/backend/internal/gen/media/v1"
)

const rpcTimeout = 2 * time.Second

var _ app.Media = (*Client)(nil)

// Client is a MediaService client with a per-RPC deadline.
type Client struct {
	api mediav1.MediaServiceClient
}

func New(conn *grpc.ClientConn) *Client {
	return &Client{api: mediav1.NewMediaServiceClient(conn)}
}

func (c *Client) ReserveDocument(ctx context.Context, apartmentID domain.ApartmentID, file domain.FileIntent) (app.ReservedFile, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.ReserveObject(ctx, &mediav1.ReserveObjectRequest{
		ApartmentId: string(apartmentID),
		ContentType: file.ContentType,
		ByteSize:    file.ByteSize,
		Purpose:     "document",
	})
	if err != nil {
		return app.ReservedFile{}, mapErr(err)
	}
	objectID, err := domain.ParseObjectID(resp.GetObjectId())
	if err != nil {
		return app.ReservedFile{}, fmt.Errorf("reserve document: %w", err)
	}
	upload := resp.GetUpload()
	out := app.ReservedFile{ObjectID: objectID}
	if upload != nil {
		out.Upload = app.PresignedUpload{
			Method:    upload.GetMethod(),
			URL:       upload.GetUrl(),
			Headers:   upload.GetHeaders(),
			ExpiresAt: upload.GetExpiresAt(),
		}
	}
	return out, nil
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	switch status.Code(err) {
	case codes.InvalidArgument:
		return domain.ErrInvalidFile
	case codes.Unavailable, codes.DeadlineExceeded:
		return domain.ErrMediaUnavailable
	default:
		return fmt.Errorf("media rpc: %w", err)
	}
}
