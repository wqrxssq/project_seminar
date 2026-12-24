// Package mediagrpc calls media.v1 to reserve a reading photo.
package mediagrpc

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	mediav1 "github.com/wqrxssq/project_seminar/backend/internal/gen/media/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/domain"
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

func (c *Client) ReservePhoto(ctx context.Context, apartmentID domain.ApartmentID, photo domain.PhotoIntent) (app.ReservedPhoto, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.ReserveObject(ctx, &mediav1.ReserveObjectRequest{
		ApartmentId: string(apartmentID),
		ContentType: photo.ContentType,
		ByteSize:    photo.ByteSize,
		Purpose:     "reading_photo",
	})
	if err != nil {
		return app.ReservedPhoto{}, mapErr(err)
	}
	objectID, err := domain.ParseObjectID(resp.GetObjectId())
	if err != nil {
		return app.ReservedPhoto{}, fmt.Errorf("reserve photo: %w", err)
	}
	upload := resp.GetUpload()
	out := app.ReservedPhoto{ObjectID: objectID}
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
		return domain.ErrInvalidPhoto
	case codes.Unavailable, codes.DeadlineExceeded:
		return domain.ErrMediaUnavailable
	default:
		return fmt.Errorf("media rpc: %w", err)
	}
}
