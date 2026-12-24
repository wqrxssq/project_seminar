// Package grpcserver serves media.v1 on top of the object use cases.
package grpcserver

import (
	"context"
	"errors"
	"io"
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	mediav1 "github.com/wqrxssq/project_seminar/backend/internal/gen/media/v1"
	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/domain"
)

const chunkSize = 64 << 10

// Server implements mediav1.MediaServiceServer.
type Server struct {
	mediav1.UnimplementedMediaServiceServer
	reserve  *app.ReserveObject
	complete *app.CompleteObject
	download *app.DownloadObject
	logger   *slog.Logger
}

func NewServer(reserve *app.ReserveObject, complete *app.CompleteObject, download *app.DownloadObject, logger *slog.Logger) *Server {
	return &Server{reserve: reserve, complete: complete, download: download, logger: logger}
}

// Bind returns a grpcx register hook so the composition root does not
// import google.golang.org/grpc.
func Bind(s *Server) func(*grpc.Server) {
	return func(srv *grpc.Server) {
		mediav1.RegisterMediaServiceServer(srv, s)
	}
}

func (s *Server) ReserveObject(ctx context.Context, req *mediav1.ReserveObjectRequest) (*mediav1.ReserveObjectResponse, error) {
	got, err := s.reserve.Handle(ctx, req.GetApartmentId(), req.GetPurpose(), req.GetContentType(), req.GetByteSize())
	if err != nil {
		return nil, s.mapErr(ctx, "ReserveObject", err)
	}
	return &mediav1.ReserveObjectResponse{
		ObjectId: string(got.Object.ID),
		Upload: &mediav1.PresignedUpload{
			Method: got.Upload.Method, Url: got.Upload.URL, Headers: got.Upload.Headers, ExpiresAt: got.Upload.ExpiresAt,
		},
	}, nil
}

func (s *Server) CompleteObject(ctx context.Context, req *mediav1.CompleteObjectRequest) (*mediav1.CompleteObjectResponse, error) {
	got, err := s.complete.Handle(ctx, req.GetUserId(), req.GetObjectId())
	if err != nil {
		return nil, s.mapErr(ctx, "CompleteObject", err)
	}
	return &mediav1.CompleteObjectResponse{
		ObjectId: string(got.ID), Status: got.Status, RejectReason: got.RejectReason,
	}, nil
}

func (s *Server) DownloadObject(req *mediav1.DownloadObjectRequest, stream mediav1.MediaService_DownloadObjectServer) error {
	got, err := s.download.Handle(stream.Context(), req.GetUserId(), req.GetObjectId())
	if err != nil {
		return s.mapErr(stream.Context(), "DownloadObject", err)
	}
	defer func() { _ = got.Body.Close() }()
	buf := make([]byte, chunkSize)
	first := true
	for {
		n, readErr := got.Body.Read(buf)
		if n > 0 {
			chunk := &mediav1.DownloadObjectResponse{Data: buf[:n]}
			if first {
				chunk.ContentType = got.ContentType
				first = false
			}
			if err := stream.Send(chunk); err != nil {
				return err //nolint:wrapcheck // gRPC stream errors stay as returned
			}
		}
		if errors.Is(readErr, io.EOF) {
			if first {
				return stream.Send(&mediav1.DownloadObjectResponse{ContentType: got.ContentType}) //nolint:wrapcheck // gRPC stream errors stay as returned
			}
			return nil
		}
		if readErr != nil {
			return s.mapErr(stream.Context(), "DownloadObject", readErr)
		}
	}
}

func (s *Server) mapErr(ctx context.Context, method string, err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidUserID),
		errors.Is(err, domain.ErrInvalidApartmentID),
		errors.Is(err, domain.ErrInvalidObjectID),
		errors.Is(err, domain.ErrInvalidPurpose),
		errors.Is(err, domain.ErrPhotoType),
		errors.Is(err, domain.ErrPhotoTooLarge),
		errors.Is(err, domain.ErrSizeMismatch):
		return status.Error(codes.InvalidArgument, err.Error()) //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrNotMember):
		return status.Error(codes.PermissionDenied, "not a member") //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrObjectNotFound):
		return status.Error(codes.NotFound, "object not found") //nolint:wrapcheck // gRPC status must stay a status error
	default:
		s.logger.ErrorContext(ctx, "rpc failed", "method", method, "err", err)
		return status.Error(codes.Internal, "internal error") //nolint:wrapcheck // gRPC status must stay a status error
	}
}
