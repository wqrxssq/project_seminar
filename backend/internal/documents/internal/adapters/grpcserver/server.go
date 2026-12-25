// Package grpcserver serves documents.v1 on top of the archive use cases.
package grpcserver

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/domain"
	documentsv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/documents/v1"
)

// Server implements documentsv1.DocumentsServiceServer.
type Server struct {
	documentsv1.UnimplementedDocumentsServiceServer
	list      *app.ListDocuments
	create    *app.CreateDocument
	deleteDoc *app.DeleteDocument
	download  *app.AuthorizeDownload
	logger    *slog.Logger
}

func NewServer(list *app.ListDocuments, create *app.CreateDocument, deleteDoc *app.DeleteDocument, download *app.AuthorizeDownload, logger *slog.Logger) *Server {
	return &Server{list: list, create: create, deleteDoc: deleteDoc, download: download, logger: logger}
}

// Bind returns a grpcx register hook so the composition root does not
// import google.golang.org/grpc.
func Bind(s *Server) func(*grpc.Server) {
	return func(srv *grpc.Server) {
		documentsv1.RegisterDocumentsServiceServer(srv, s)
	}
}

func (s *Server) ListDocuments(ctx context.Context, req *documentsv1.ListDocumentsRequest) (*documentsv1.ListDocumentsResponse, error) {
	rows, err := s.list.Handle(ctx, req.GetUserId(), req.GetApartmentId())
	if err != nil {
		return nil, s.mapErr(ctx, "ListDocuments", err)
	}
	out := make([]*documentsv1.Document, 0, len(rows))
	for i := range rows {
		out = append(out, toDocument(rows[i]))
	}
	return &documentsv1.ListDocumentsResponse{Documents: out}, nil
}

func (s *Server) CreateDocument(ctx context.Context, req *documentsv1.CreateDocumentRequest) (*documentsv1.CreateDocumentResponse, error) {
	got, err := s.create.Handle(ctx, req.GetUserId(), req.GetApartmentId(), req.GetTitle(), req.GetType(), req.GetVisibility(), req.GetExpiresOn(), req.GetContentType(), req.GetByteSize())
	if err != nil {
		return nil, s.mapErr(ctx, "CreateDocument", err)
	}
	return &documentsv1.CreateDocumentResponse{
		Document: toDocument(got.Document),
		Upload: &documentsv1.PresignedUpload{
			Method: got.Upload.Method, Url: got.Upload.URL, Headers: got.Upload.Headers, ExpiresAt: got.Upload.ExpiresAt,
		},
	}, nil
}

func (s *Server) DeleteDocument(ctx context.Context, req *documentsv1.DeleteDocumentRequest) (*documentsv1.DeleteDocumentResponse, error) {
	if err := s.deleteDoc.Handle(ctx, req.GetUserId(), req.GetApartmentId(), req.GetDocumentId()); err != nil {
		return nil, s.mapErr(ctx, "DeleteDocument", err)
	}
	return &documentsv1.DeleteDocumentResponse{}, nil
}

func (s *Server) AuthorizeDownload(ctx context.Context, req *documentsv1.AuthorizeDownloadRequest) (*documentsv1.AuthorizeDownloadResponse, error) {
	if err := s.download.Handle(ctx, req.GetUserId(), req.GetObjectId()); err != nil {
		return nil, s.mapErr(ctx, "AuthorizeDownload", err)
	}
	return &documentsv1.AuthorizeDownloadResponse{}, nil
}

func (s *Server) mapErr(ctx context.Context, method string, err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidUserID),
		errors.Is(err, domain.ErrInvalidApartmentID),
		errors.Is(err, domain.ErrInvalidDocumentID),
		errors.Is(err, domain.ErrInvalidTitle),
		errors.Is(err, domain.ErrInvalidType),
		errors.Is(err, domain.ErrInvalidVisibility),
		errors.Is(err, domain.ErrInvalidDate),
		errors.Is(err, domain.ErrInvalidFile),
		errors.Is(err, domain.ErrFileType),
		errors.Is(err, domain.ErrFileTooLarge):
		return status.Error(codes.InvalidArgument, err.Error()) //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrNotMember), errors.Is(err, domain.ErrCannotDelete):
		return status.Error(codes.PermissionDenied, err.Error()) //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrDocumentNotFound):
		return status.Error(codes.NotFound, err.Error()) //nolint:wrapcheck // gRPC status must stay a status error
	case errors.Is(err, domain.ErrMediaUnavailable):
		return status.Error(codes.Unavailable, "media unavailable") //nolint:wrapcheck // gRPC status must stay a status error
	default:
		s.logger.ErrorContext(ctx, "rpc failed", "method", method, "err", err)
		return status.Error(codes.Internal, "internal error") //nolint:wrapcheck // gRPC status must stay a status error
	}
}

func toDocument(doc domain.Document) *documentsv1.Document {
	return &documentsv1.Document{
		Id: string(doc.ID), Title: doc.Title, Type: string(doc.Type), Visibility: string(doc.Visibility),
		ExpiresOn: string(doc.ExpiresOn), Status: string(doc.Status), ObjectId: string(doc.ObjectID),
	}
}
