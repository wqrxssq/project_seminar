package app

import (
	"context"
	"errors"

	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/domain"
)

// Store persists archive metadata.
type Store interface {
	Insert(ctx context.Context, doc domain.Document) error
	Get(ctx context.Context, apartmentID domain.ApartmentID, id domain.DocumentID) (domain.Document, error)
	GetByObject(ctx context.Context, objectID domain.ObjectID) (domain.Document, error)
	ListAvailable(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Document, error)
	MarkAvailable(ctx context.Context, objectID domain.ObjectID) error
	DeleteByObject(ctx context.Context, objectID domain.ObjectID) error
	MarkDeleted(ctx context.Context, apartmentID domain.ApartmentID, id domain.DocumentID) error
}

// Access is the caller's current membership.
type Access struct {
	Role       domain.Role
	Generation int
}

// Membership authorizes apartment access.
type Membership interface {
	Authorize(ctx context.Context, apartmentID domain.ApartmentID, userID domain.UserID) (Access, error)
}

// Media reserves a document object and returns a presigned PUT.
type Media interface {
	ReserveDocument(ctx context.Context, apartmentID domain.ApartmentID, file domain.FileIntent) (ReservedFile, error)
}

// ReservedFile is the object id and the upload the phone must complete.
type ReservedFile struct {
	ObjectID domain.ObjectID
	Upload   PresignedUpload
}

// PresignedUpload is the PUT the phone sends to object storage.
type PresignedUpload struct {
	Method    string
	URL       string
	Headers   map[string]string
	ExpiresAt string
}

// WriteResult is the create response: waiting for bytes.
type WriteResult struct {
	Document domain.Document
	Upload   PresignedUpload
}

// Events writes document.dated on the current transaction.
type Events interface {
	DocumentDated(ctx context.Context, doc domain.Document) error
}

// IDGenerator issues document ids.
type IDGenerator interface {
	NewDocumentID() domain.DocumentID
}

// TxManager runs fn in one database transaction.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(context.Context) error) error
}

// ErrNotFound is returned by Store when a row is missing.
var ErrNotFound = errors.New("not found")

const (
	// EventDocumentDated is consumed by calendar (R6).
	EventDocumentDated = "document.dated"
	// EventObjectCommitted is emitted by media after the bytes match the reservation.
	EventObjectCommitted = "object.committed"
	// EventObjectRejected is emitted by media when size, type, or hash fail.
	EventObjectRejected = "object.rejected"
)
