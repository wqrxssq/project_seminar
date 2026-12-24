// Package mediagrpc calls media.v1.MediaService.
package mediagrpc

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	mediav1 "github.com/wqrxssq/project_seminar/backend/internal/gen/media/v1"
)

const (
	rpcTimeout      = 2 * time.Second
	downloadTimeout = 15 * time.Second
	maxPhotoBytes   = 20 << 20
)

var (
	// ErrNotMember is returned when the caller has no role in the apartment.
	ErrNotMember = errors.New("not a member")
	// ErrNotFound is returned when the object is missing or not committed.
	ErrNotFound = errors.New("not found")
	// ErrInvalidArgument is a rejected object id.
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrUnavailable is returned when object storage cannot be reached.
	ErrUnavailable = errors.New("unavailable")
)

// Completion is the check result after the phone PUT the bytes.
type Completion struct {
	ObjectID     string
	Status       string
	RejectReason string
}

// Download is a membership-checked object payload.
type Download struct {
	ContentType string
	Body        []byte
}

// Client is a MediaService client with a per-RPC deadline.
type Client struct {
	api mediav1.MediaServiceClient
}

func New(conn *grpc.ClientConn) *Client {
	return &Client{api: mediav1.NewMediaServiceClient(conn)}
}

func (c *Client) CompleteObject(ctx context.Context, userID, objectID string) (Completion, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.CompleteObject(ctx, &mediav1.CompleteObjectRequest{UserId: userID, ObjectId: objectID})
	if err != nil {
		return Completion{}, mapErr(err)
	}
	return Completion{
		ObjectID: resp.GetObjectId(), Status: resp.GetStatus(), RejectReason: resp.GetRejectReason(),
	}, nil
}

func (c *Client) DownloadObject(ctx context.Context, userID, objectID string) (Download, error) {
	ctx, cancel := context.WithTimeout(ctx, downloadTimeout)
	defer cancel()
	stream, err := c.api.DownloadObject(ctx, &mediav1.DownloadObjectRequest{UserId: userID, ObjectId: objectID})
	if err != nil {
		return Download{}, mapErr(err)
	}
	var contentType string
	var buf bytes.Buffer
	for {
		chunk, recvErr := stream.Recv()
		if errors.Is(recvErr, io.EOF) {
			return Download{ContentType: contentType, Body: buf.Bytes()}, nil
		}
		if recvErr != nil {
			return Download{}, mapErr(recvErr)
		}
		if contentType == "" {
			contentType = chunk.GetContentType()
		}
		if buf.Len()+len(chunk.GetData()) > maxPhotoBytes {
			return Download{}, errors.New("media rpc: object exceeds 20 MB")
		}
		if _, err := buf.Write(chunk.GetData()); err != nil {
			return Download{}, fmt.Errorf("media rpc: %w", err)
		}
	}
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	st, ok := status.FromError(err)
	if !ok {
		return fmt.Errorf("media rpc: %w", err)
	}
	switch st.Code() {
	case codes.InvalidArgument:
		return fmt.Errorf("%w: %s", ErrInvalidArgument, st.Message())
	case codes.PermissionDenied:
		return ErrNotMember
	case codes.NotFound:
		return ErrNotFound
	case codes.Unavailable:
		return ErrUnavailable
	case codes.DeadlineExceeded:
		return fmt.Errorf("media rpc: %w", context.DeadlineExceeded)
	case codes.Canceled:
		return fmt.Errorf("media rpc: %w", context.Canceled)
	default:
		return fmt.Errorf("media rpc: %w", err)
	}
}
