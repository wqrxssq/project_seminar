// Package grpcserver serves metering.v1 on top of the meter and reading use cases.
package grpcserver

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	meteringv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/metering/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/domain"
)

// Server implements meteringv1.MeteringServiceServer.
type Server struct {
	meteringv1.UnimplementedMeteringServiceServer
	listMeters   *app.ListMeters
	createMeter  *app.CreateMeter
	listReadings *app.ListReadings
	getReading   *app.GetReading
	putReading   *app.PutReading
	logger       *slog.Logger
}

func NewServer(
	listMeters *app.ListMeters,
	createMeter *app.CreateMeter,
	listReadings *app.ListReadings,
	getReading *app.GetReading,
	putReading *app.PutReading,
	logger *slog.Logger,
) *Server {
	return &Server{
		listMeters: listMeters, createMeter: createMeter, listReadings: listReadings,
		getReading: getReading, putReading: putReading, logger: logger,
	}
}

// Bind returns a grpcx register hook so the composition root does not
// import google.golang.org/grpc.
func Bind(s *Server) func(*grpc.Server) {
	return func(srv *grpc.Server) {
		meteringv1.RegisterMeteringServiceServer(srv, s)
	}
}

func (s *Server) ListMeters(ctx context.Context, req *meteringv1.ListMetersRequest) (*meteringv1.ListMetersResponse, error) {
	rows, err := s.listMeters.Handle(ctx, req.GetUserId(), req.GetApartmentId())
	if err != nil {
		return nil, s.mapErr(ctx, "ListMeters", err)
	}
	out := make([]*meteringv1.Meter, 0, len(rows))
	for _, row := range rows {
		out = append(out, toMeter(row))
	}
	return &meteringv1.ListMetersResponse{Meters: out}, nil
}

func (s *Server) CreateMeter(ctx context.Context, req *meteringv1.CreateMeterRequest) (*meteringv1.CreateMeterResponse, error) {
	got, err := s.createMeter.Handle(ctx, req.GetUserId(), req.GetApartmentId(), req.GetKind(), req.GetName())
	if err != nil {
		return nil, s.mapErr(ctx, "CreateMeter", err)
	}
	return &meteringv1.CreateMeterResponse{Meter: toMeter(got)}, nil
}

func (s *Server) ListReadings(ctx context.Context, req *meteringv1.ListReadingsRequest) (*meteringv1.ListReadingsResponse, error) {
	rows, err := s.listReadings.Handle(ctx, req.GetUserId(), req.GetApartmentId(), req.GetMeterId())
	if err != nil {
		return nil, s.mapErr(ctx, "ListReadings", err)
	}
	out := make([]*meteringv1.Reading, 0, len(rows))
	for _, row := range rows {
		out = append(out, toReading(row))
	}
	return &meteringv1.ListReadingsResponse{Readings: out}, nil
}

func (s *Server) GetReading(ctx context.Context, req *meteringv1.GetReadingRequest) (*meteringv1.GetReadingResponse, error) {
	got, err := s.getReading.Handle(ctx, req.GetUserId(), req.GetApartmentId(), req.GetMeterId(), req.GetMonth())
	if err != nil {
		return nil, s.mapErr(ctx, "GetReading", err)
	}
	return &meteringv1.GetReadingResponse{Reading: toReading(got)}, nil
}

func (s *Server) PutReading(ctx context.Context, req *meteringv1.PutReadingRequest) (*meteringv1.PutReadingResponse, error) {
	var photo *domain.PhotoIntent
	if req.GetPhoto() != nil {
		photo = &domain.PhotoIntent{ContentType: req.GetPhoto().GetContentType(), ByteSize: req.GetPhoto().GetByteSize()}
	}
	got, err := s.putReading.Handle(ctx, req.GetUserId(), req.GetApartmentId(), req.GetMeterId(), req.GetMonth(), req.GetValue(), req.GetReadOn(), photo)
	if err != nil {
		return nil, s.mapErr(ctx, "PutReading", err)
	}
	resp := &meteringv1.PutReadingResponse{Reading: toReading(got.Reading)}
	if got.Upload != nil {
		resp.Upload = &meteringv1.PresignedUpload{
			Method: got.Upload.Method, Url: got.Upload.URL, Headers: got.Upload.Headers, ExpiresAt: got.Upload.ExpiresAt,
		}
	}
	return resp, nil
}

func (s *Server) mapErr(ctx context.Context, method string, err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidUserID),
		errors.Is(err, domain.ErrInvalidApartmentID),
		errors.Is(err, domain.ErrInvalidMeterID),
		errors.Is(err, domain.ErrInvalidKind),
		errors.Is(err, domain.ErrInvalidName),
		errors.Is(err, domain.ErrInvalidMonth),
		errors.Is(err, domain.ErrInvalidReadOn),
		errors.Is(err, domain.ErrInvalidValue),
		errors.Is(err, domain.ErrInvalidPhoto),
		errors.Is(err, domain.ErrPhotoType),
		errors.Is(err, domain.ErrPhotoTooLarge):
		return status.Error(codes.InvalidArgument, err.Error()) //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrNotMember), errors.Is(err, domain.ErrCannotSubmit):
		return status.Error(codes.PermissionDenied, err.Error()) //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrMeterNotFound), errors.Is(err, domain.ErrReadingNotFound):
		return status.Error(codes.NotFound, err.Error()) //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrMediaUnavailable):
		return status.Error(codes.Unavailable, "media unavailable") //nolint:wrapcheck // gRPC status must stay a status error
	default:
		s.logger.ErrorContext(ctx, "rpc failed", "method", method, "err", err)
		return status.Error(codes.Internal, "internal error") //nolint:wrapcheck // gRPC status must stay a status error
	}
}

func toMeter(m domain.Meter) *meteringv1.Meter {
	return &meteringv1.Meter{Id: string(m.ID), Kind: string(m.Kind), Name: m.Name}
}

func toReading(r domain.Reading) *meteringv1.Reading {
	return &meteringv1.Reading{
		MeterId: string(r.MeterID), Month: string(r.Month), Value: r.Value,
		ReadOn: r.ReadOn, Status: r.Status, PhotoObjectId: string(r.PhotoObjectID),
	}
}
