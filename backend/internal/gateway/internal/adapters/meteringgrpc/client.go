// Package meteringgrpc calls metering.v1.MeteringService.
package meteringgrpc

import (
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	meteringv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/metering/v1"
)

const rpcTimeout = 2 * time.Second

var (
	// ErrNotMember is returned when the caller has no role in the apartment.
	ErrNotMember = errors.New("not a member")
	// ErrCannotSubmit is returned when this role may not submit readings now.
	ErrCannotSubmit = errors.New("cannot submit reading")
	// ErrNotFound is returned when the meter or committed reading is missing.
	ErrNotFound = errors.New("not found")
	// ErrInvalidArgument is a rejected id, kind, month, or photo intent.
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrUnavailable is returned when media cannot reserve a photo.
	ErrUnavailable = errors.New("unavailable")
)

// Meter is one counter as returned by metering.
type Meter struct {
	ID   string
	Kind string
	Name string
}

// PhotoIntent is the declared JPEG or PNG the phone will PUT.
type PhotoIntent struct {
	ContentType string
	ByteSize    int64
}

// Reading is the current month row, or an awaiting photo submit.
type Reading struct {
	MeterID       string
	Month         string
	Value         float64
	ReadOn        string
	Status        string
	PhotoObjectID string
}

// PresignedUpload is the PUT the phone sends to object storage.
type PresignedUpload struct {
	Method    string
	URL       string
	Headers   map[string]string
	ExpiresAt string
}

// WriteResult is the PUT response: committed now, or waiting for photo bytes.
type WriteResult struct {
	Reading Reading
	Upload  *PresignedUpload
}

// Client is a MeteringService client with a per-RPC deadline.
type Client struct {
	api meteringv1.MeteringServiceClient
}

func New(conn *grpc.ClientConn) *Client {
	return &Client{api: meteringv1.NewMeteringServiceClient(conn)}
}

func (c *Client) ListMeters(ctx context.Context, userID, apartmentID string) ([]Meter, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.ListMeters(ctx, &meteringv1.ListMetersRequest{UserId: userID, ApartmentId: apartmentID})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]Meter, 0, len(resp.GetMeters()))
	for _, row := range resp.GetMeters() {
		out = append(out, meterFrom(row))
	}
	return out, nil
}

func (c *Client) CreateMeter(ctx context.Context, userID, apartmentID, kind, name string) (Meter, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.CreateMeter(ctx, &meteringv1.CreateMeterRequest{
		UserId: userID, ApartmentId: apartmentID, Kind: kind, Name: name,
	})
	if err != nil {
		return Meter{}, mapErr(err)
	}
	return meterFrom(resp.GetMeter()), nil
}

func (c *Client) ListReadings(ctx context.Context, userID, apartmentID, meterID string) ([]Reading, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.ListReadings(ctx, &meteringv1.ListReadingsRequest{
		UserId: userID, ApartmentId: apartmentID, MeterId: meterID,
	})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]Reading, 0, len(resp.GetReadings()))
	for _, row := range resp.GetReadings() {
		out = append(out, readingFrom(row))
	}
	return out, nil
}

func (c *Client) GetReading(ctx context.Context, userID, apartmentID, meterID, month string) (Reading, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.GetReading(ctx, &meteringv1.GetReadingRequest{
		UserId: userID, ApartmentId: apartmentID, MeterId: meterID, Month: month,
	})
	if err != nil {
		return Reading{}, mapErr(err)
	}
	return readingFrom(resp.GetReading()), nil
}

func (c *Client) PutReading(
	ctx context.Context,
	userID, apartmentID, meterID, month string,
	value float64,
	readOn string,
	photo *PhotoIntent,
) (WriteResult, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	req := &meteringv1.PutReadingRequest{
		UserId: userID, ApartmentId: apartmentID, MeterId: meterID, Month: month,
		Value: value, ReadOn: readOn,
	}
	if photo != nil {
		req.Photo = &meteringv1.PhotoIntent{ContentType: photo.ContentType, ByteSize: photo.ByteSize}
	}
	resp, err := c.api.PutReading(ctx, req)
	if err != nil {
		return WriteResult{}, mapErr(err)
	}
	out := WriteResult{Reading: readingFrom(resp.GetReading())}
	if upload := resp.GetUpload(); upload != nil {
		out.Upload = &PresignedUpload{
			Method: upload.GetMethod(), URL: upload.GetUrl(),
			Headers: upload.GetHeaders(), ExpiresAt: upload.GetExpiresAt(),
		}
	}
	return out, nil
}

func meterFrom(row *meteringv1.Meter) Meter {
	if row == nil {
		return Meter{}
	}
	return Meter{ID: row.GetId(), Kind: row.GetKind(), Name: row.GetName()}
}

func readingFrom(row *meteringv1.Reading) Reading {
	if row == nil {
		return Reading{}
	}
	return Reading{
		MeterID: row.GetMeterId(), Month: row.GetMonth(), Value: row.GetValue(),
		ReadOn: row.GetReadOn(), Status: row.GetStatus(), PhotoObjectID: row.GetPhotoObjectId(),
	}
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	st, ok := status.FromError(err)
	if !ok {
		return fmt.Errorf("metering rpc: %w", err)
	}
	switch st.Code() {
	case codes.InvalidArgument:
		return fmt.Errorf("%w: %s", ErrInvalidArgument, st.Message())
	case codes.PermissionDenied:
		if st.Message() == ErrCannotSubmit.Error() {
			return ErrCannotSubmit
		}
		return ErrNotMember
	case codes.NotFound:
		return ErrNotFound
	case codes.Unavailable:
		return ErrUnavailable
	case codes.DeadlineExceeded:
		return fmt.Errorf("metering rpc: %w", context.DeadlineExceeded)
	case codes.Canceled:
		return fmt.Errorf("metering rpc: %w", context.Canceled)
	default:
		return fmt.Errorf("metering rpc: %w", err)
	}
}
