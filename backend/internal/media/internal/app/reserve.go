package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/domain"
)

// ReserveResult is the object id and the presigned PUT.
type ReserveResult struct {
	Object domain.Object
	Upload PresignedUpload
}

// ReserveObject stores a pending reading photo and signs a PUT.
type ReserveObject struct {
	store Store
	blobs Blobs
	ids   IDGenerator
}

func NewReserveObject(store Store, blobs Blobs, ids IDGenerator) *ReserveObject {
	return &ReserveObject{store: store, blobs: blobs, ids: ids}
}

func (uc *ReserveObject) Handle(ctx context.Context, rawApartmentID, purpose, contentType string, size int64) (ReserveResult, error) {
	apartmentID, err := domain.ParseApartmentID(rawApartmentID)
	if err != nil {
		return ReserveResult{}, err
	}
	obj, err := domain.NewReserved(uc.ids.NewObjectID(), apartmentID, purpose, contentType, size)
	if err != nil {
		return ReserveResult{}, err
	}
	if err := uc.store.Insert(ctx, obj); err != nil {
		return ReserveResult{}, fmt.Errorf("insert object: %w", err)
	}
	upload, err := uc.blobs.PresignPut(ctx, obj.Key, obj.ContentType, obj.DeclaredSize)
	if err != nil {
		return ReserveResult{}, fmt.Errorf("presign put: %w", err)
	}
	return ReserveResult{Object: obj, Upload: upload}, nil
}
