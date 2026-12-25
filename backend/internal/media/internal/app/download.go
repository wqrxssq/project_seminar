package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/domain"
)

// Download is a membership-checked byte stream of a committed object.
type Download struct {
	ContentType string
	Body        io.ReadCloser
}

// DownloadObject re-checks membership, then opens the committed bytes.
// A document also asks documents whether this caller may see the file.
type DownloadObject struct {
	store      Store
	membership Membership
	documents  Documents
	blobs      Blobs
}

func NewDownloadObject(store Store, membership Membership, documents Documents, blobs Blobs) *DownloadObject {
	return &DownloadObject{store: store, membership: membership, documents: documents, blobs: blobs}
}

func (uc *DownloadObject) Handle(ctx context.Context, rawUserID, rawObjectID string) (Download, error) {
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return Download{}, err
	}
	objectID, err := domain.ParseObjectID(rawObjectID)
	if err != nil {
		return Download{}, err
	}
	obj, err := uc.store.Get(ctx, objectID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return Download{}, domain.ErrObjectNotFound
		}
		return Download{}, fmt.Errorf("load object: %w", err)
	}
	if err := uc.membership.Authorize(ctx, obj.ApartmentID, userID); err != nil {
		return Download{}, err
	}
	if obj.Purpose == domain.PurposeDocument() {
		if uc.documents == nil {
			return Download{}, errors.New("documents authorizer is missing")
		}
		if err := uc.documents.AuthorizeDownload(ctx, userID, objectID); err != nil {
			return Download{}, err
		}
	}
	if obj.Status != domain.StatusCommitted() {
		return Download{}, domain.ErrObjectNotFound
	}
	body, err := uc.blobs.Get(ctx, obj.Key)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return Download{}, domain.ErrObjectNotFound
		}
		return Download{}, fmt.Errorf("read object: %w", err)
	}
	if domain.Digest(body) != obj.SHA256 || int64(len(body)) != obj.ActualSize {
		return Download{}, domain.ErrObjectNotFound
	}
	return Download{ContentType: obj.ContentType, Body: io.NopCloser(bytes.NewReader(body))}, nil
}
