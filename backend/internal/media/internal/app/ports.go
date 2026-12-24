// Package app holds media use cases and the ports they need.
package app

import (
	"context"
	"errors"

	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/domain"
)

// Store persists object reservations and check results.
type Store interface {
	Insert(ctx context.Context, obj domain.Object) error
	Get(ctx context.Context, id domain.ObjectID) (domain.Object, error)
	MarkCommitted(ctx context.Context, id domain.ObjectID, key string, size int64, sha256 string) error
	MarkRejected(ctx context.Context, id domain.ObjectID, reason string) error
}

// Membership re-checks apartment access on complete and download.
type Membership interface {
	Authorize(ctx context.Context, apartmentID domain.ApartmentID, userID domain.UserID) error
}

// Documents decides whether a committed document object is visible (NFR-7).
type Documents interface {
	AuthorizeDownload(ctx context.Context, userID domain.UserID, objectID domain.ObjectID) error
}

// Blobs stores private object bytes.
type Blobs interface {
	PresignPut(ctx context.Context, key, contentType string, size int64) (PresignedUpload, error)
	Put(ctx context.Context, key, contentType string, body []byte) error
	Get(ctx context.Context, key string) ([]byte, error)
}

// PresignedUpload is the PUT the phone sends to object storage.
type PresignedUpload struct {
	Method    string
	URL       string
	Headers   map[string]string
	ExpiresAt string
}

// Events writes object.committed and object.rejected on the current transaction.
type Events interface {
	ObjectCommitted(ctx context.Context, obj domain.Object) error
	ObjectRejected(ctx context.Context, obj domain.Object) error
}

// IDGenerator issues object ids.
type IDGenerator interface {
	NewObjectID() domain.ObjectID
}

// TxManager runs fn in one database transaction.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(context.Context) error) error
}

// ErrNotFound is returned by Store when the object row is missing.
var ErrNotFound = errors.New("not found")
