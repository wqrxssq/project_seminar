// Package documentsgrpc calls documents.v1.DocumentsService.
package documentsgrpc

import (
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	documentsv1 "github.com/wqrxssq/project_seminar/backend/internal/gen/documents/v1"
)

const rpcTimeout = 2 * time.Second

var (
	// ErrNotMember is returned when the caller has no role in the apartment.
	ErrNotMember = errors.New("not a member")
	// ErrCannotDelete is returned when a tenant tries to delete another side's file.
	ErrCannotDelete = errors.New("cannot delete")
	// ErrNotFound is returned when the document is missing or hidden.
	ErrNotFound = errors.New("not found")
	// ErrInvalidArgument is a rejected id, title, type, visibility, date, or file.
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrUnavailable is returned when media cannot reserve a document.
	ErrUnavailable = errors.New("unavailable")
)

// Document is one archive row as returned by documents.
type Document struct {
	ID         string
	Title      string
	Type       string
	Visibility string
	ExpiresOn  string
	Status     string
	ObjectID   string
}

// PresignedUpload is the PUT the phone sends to object storage.
type PresignedUpload struct {
	Method    string
	URL       string
	Headers   map[string]string
	ExpiresAt string
}

// WriteResult is the created document waiting for bytes.
type WriteResult struct {
	Document Document
	Upload   *PresignedUpload
}

// Client is a DocumentsService client with a per-RPC deadline.
type Client struct {
	api documentsv1.DocumentsServiceClient
}

func New(conn *grpc.ClientConn) *Client {
	return &Client{api: documentsv1.NewDocumentsServiceClient(conn)}
}

func (c *Client) ListDocuments(ctx context.Context, userID, apartmentID string) ([]Document, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.ListDocuments(ctx, &documentsv1.ListDocumentsRequest{
		UserId: userID, ApartmentId: apartmentID,
	})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]Document, 0, len(resp.GetDocuments()))
	for _, row := range resp.GetDocuments() {
		out = append(out, documentFrom(row))
	}
	return out, nil
}

func (c *Client) CreateDocument(
	ctx context.Context,
	userID, apartmentID, title, typ, visibility, expiresOn, contentType string,
	byteSize int64,
) (WriteResult, error) {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	resp, err := c.api.CreateDocument(ctx, &documentsv1.CreateDocumentRequest{
		UserId: userID, ApartmentId: apartmentID, Title: title, Type: typ,
		Visibility: visibility, ExpiresOn: expiresOn, ContentType: contentType, ByteSize: byteSize,
	})
	if err != nil {
		return WriteResult{}, mapErr(err)
	}
	out := WriteResult{Document: documentFrom(resp.GetDocument())}
	if up := resp.GetUpload(); up != nil {
		out.Upload = &PresignedUpload{
			Method: up.GetMethod(), URL: up.GetUrl(), Headers: up.GetHeaders(), ExpiresAt: up.GetExpiresAt(),
		}
	}
	return out, nil
}

func (c *Client) DeleteDocument(ctx context.Context, userID, apartmentID, documentID string) error {
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	_, err := c.api.DeleteDocument(ctx, &documentsv1.DeleteDocumentRequest{
		UserId: userID, ApartmentId: apartmentID, DocumentId: documentID,
	})
	return mapErr(err)
}

func documentFrom(row *documentsv1.Document) Document {
	if row == nil {
		return Document{}
	}
	return Document{
		ID: row.GetId(), Title: row.GetTitle(), Type: row.GetType(), Visibility: row.GetVisibility(),
		ExpiresOn: row.GetExpiresOn(), Status: row.GetStatus(), ObjectID: row.GetObjectId(),
	}
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	st, ok := status.FromError(err)
	if !ok {
		return fmt.Errorf("documents rpc: %w", err)
	}
	switch st.Code() {
	case codes.InvalidArgument:
		return fmt.Errorf("%w: %s", ErrInvalidArgument, st.Message())
	case codes.PermissionDenied:
		if st.Message() == "cannot delete document" {
			return ErrCannotDelete
		}
		return ErrNotMember
	case codes.NotFound:
		return ErrNotFound
	case codes.Unavailable:
		return ErrUnavailable
	case codes.DeadlineExceeded:
		return fmt.Errorf("documents rpc: %w", context.DeadlineExceeded)
	case codes.Canceled:
		return fmt.Errorf("documents rpc: %w", context.Canceled)
	default:
		return fmt.Errorf("documents rpc: %w", err)
	}
}
