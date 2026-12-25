package app_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/domain"
)

const (
	apartmentA = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	userMember = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	userOut    = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	objectID   = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
)

type memStore struct {
	mu   sync.Mutex
	objs map[domain.ObjectID]domain.Object
}

func newMemStore() *memStore {
	return &memStore{objs: make(map[domain.ObjectID]domain.Object)}
}

func (s *memStore) Insert(_ context.Context, obj domain.Object) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.objs[obj.ID] = obj
	return nil
}

func (s *memStore) Get(_ context.Context, id domain.ObjectID) (domain.Object, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	obj, ok := s.objs[id]
	if !ok {
		return domain.Object{}, app.ErrNotFound
	}
	return obj, nil
}

func (s *memStore) MarkCommitted(_ context.Context, id domain.ObjectID, key string, size int64, sum string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	obj := s.objs[id]
	if obj.Status != domain.StatusReserved() {
		return app.ErrNotFound
	}
	obj.Key = key
	obj.Status = domain.StatusCommitted()
	obj.ActualSize = size
	obj.SHA256 = sum
	s.objs[id] = obj
	return nil
}

func (s *memStore) MarkRejected(_ context.Context, id domain.ObjectID, reason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	obj := s.objs[id]
	obj.Status = domain.StatusRejected()
	obj.RejectReason = reason
	s.objs[id] = obj
	return nil
}

type stubDocuments struct {
	deny bool
}

func (s stubDocuments) AuthorizeDownload(_ context.Context, _ domain.UserID, _ domain.ObjectID) error {
	if s.deny {
		return domain.ErrNotMember
	}
	return nil
}

type stubMembership struct{}

func (stubMembership) Authorize(_ context.Context, _ domain.ApartmentID, userID domain.UserID) error {
	if userID != userMember {
		return domain.ErrNotMember
	}
	return nil
}

type memBlobs struct {
	mu   sync.Mutex
	data map[string][]byte
}

func newMemBlobs() *memBlobs { return &memBlobs{data: make(map[string][]byte)} }

func (b *memBlobs) PresignPut(_ context.Context, key, contentType string, _ int64) (app.PresignedUpload, error) {
	return app.PresignedUpload{Method: "PUT", URL: "http://s3.example/" + key, Headers: map[string]string{"Content-Type": contentType}}, nil
}

func (b *memBlobs) Get(_ context.Context, key string) ([]byte, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	body, ok := b.data[key]
	if !ok {
		return nil, app.ErrNotFound
	}
	return append([]byte(nil), body...), nil
}

func (b *memBlobs) Put(_ context.Context, key, _ string, body []byte) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.data[key] = append([]byte(nil), body...)
	return nil
}

type stubIDs struct{}

func (stubIDs) NewObjectID() domain.ObjectID { return objectID }

type passthroughTx struct{}

func (passthroughTx) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type memEvents struct {
	committed []domain.Object
	rejected  []domain.Object
}

func (e *memEvents) ObjectCommitted(_ context.Context, obj domain.Object) error {
	e.committed = append(e.committed, obj)
	return nil
}

func (e *memEvents) ObjectRejected(_ context.Context, obj domain.Object) error {
	e.rejected = append(e.rejected, obj)
	return nil
}

func TestCompleteCommitsJPEGAndDownloadChecksMembership(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	blobs := newMemBlobs()
	events := &memEvents{}
	reserved, err := app.NewReserveObject(store, blobs, stubIDs{}).Handle(
		t.Context(), apartmentA, domain.PurposeReadingPhoto(), "image/jpeg", 4,
	)
	require.NoError(t, err)
	jpeg := []byte{0xff, 0xd8, 0xff, 0x01}
	require.NoError(t, blobs.Put(t.Context(), reserved.Object.Key, "image/jpeg", jpeg))

	got, err := app.NewCompleteObject(store, stubMembership{}, blobs, passthroughTx{}, events).Handle(t.Context(), userMember, objectID)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusCommitted(), got.Status)
	require.Len(t, events.committed, 1)

	dl, err := app.NewDownloadObject(store, stubMembership{}, stubDocuments{}, blobs).Handle(t.Context(), userMember, objectID)
	require.NoError(t, err)
	body, err := io.ReadAll(dl.Body)
	require.NoError(t, err)
	require.NoError(t, dl.Body.Close())
	assert.Equal(t, jpeg, body)

	_, err = app.NewDownloadObject(store, stubMembership{}, stubDocuments{}, blobs).Handle(t.Context(), userOut, objectID)
	require.ErrorIs(t, err, domain.ErrNotMember)
}

func TestCompleteRejectsPDFBytesAndKeepsObjectUncommitted(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	blobs := newMemBlobs()
	events := &memEvents{}
	reserved, err := app.NewReserveObject(store, blobs, stubIDs{}).Handle(
		t.Context(), apartmentA, domain.PurposeReadingPhoto(), "image/jpeg", 4,
	)
	require.NoError(t, err)
	require.NoError(t, blobs.Put(t.Context(), reserved.Object.Key, "image/jpeg", []byte("%PDF")))

	got, err := app.NewCompleteObject(store, stubMembership{}, blobs, passthroughTx{}, events).Handle(t.Context(), userMember, objectID)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusRejected(), got.Status)
	assert.Contains(t, got.RejectReason, "JPEG or PNG")
	require.Len(t, events.rejected, 1)

	_, err = app.NewDownloadObject(store, stubMembership{}, stubDocuments{}, blobs).Handle(t.Context(), userMember, objectID)
	require.ErrorIs(t, err, domain.ErrObjectNotFound)
}

func TestCommittedPhotoSurvivesOverwriteOfThePresignedKey(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	blobs := newMemBlobs()
	events := &memEvents{}
	reserved, err := app.NewReserveObject(store, blobs, stubIDs{}).Handle(
		t.Context(), apartmentA, domain.PurposeReadingPhoto(), "image/jpeg", 4,
	)
	require.NoError(t, err)
	jpeg := []byte{0xff, 0xd8, 0xff, 0x01}
	require.NoError(t, blobs.Put(t.Context(), reserved.Object.Key, "image/jpeg", jpeg))

	complete := app.NewCompleteObject(store, stubMembership{}, blobs, passthroughTx{}, events)
	got, err := complete.Handle(t.Context(), userMember, objectID)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusCommitted(), got.Status)
	assert.Equal(t, domain.CommittedKey(objectID), got.Key)
	committedSum := got.SHA256

	require.NoError(t, blobs.Put(t.Context(), reserved.Object.Key, "image/jpeg", []byte("%PDF-1.4 overwrite")))

	again, err := complete.Handle(t.Context(), userMember, objectID)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusCommitted(), again.Status)
	assert.Equal(t, committedSum, again.SHA256)

	dl, err := app.NewDownloadObject(store, stubMembership{}, stubDocuments{}, blobs).Handle(t.Context(), userMember, objectID)
	require.NoError(t, err)
	body, err := io.ReadAll(dl.Body)
	require.NoError(t, err)
	require.NoError(t, dl.Body.Close())
	assert.Equal(t, jpeg, body)
	sum := sha256.Sum256(body)
	assert.Equal(t, committedSum, hex.EncodeToString(sum[:]))
}

func TestDownloadRefusesCommittedBytesThatNoLongerMatchSHA256(t *testing.T) {
	t.Parallel()
	store := newMemStore()
	blobs := newMemBlobs()
	reserved, err := app.NewReserveObject(store, blobs, stubIDs{}).Handle(
		t.Context(), apartmentA, domain.PurposeReadingPhoto(), "image/jpeg", 4,
	)
	require.NoError(t, err)
	jpeg := []byte{0xff, 0xd8, 0xff, 0x01}
	require.NoError(t, blobs.Put(t.Context(), reserved.Object.Key, "image/jpeg", jpeg))
	got, err := app.NewCompleteObject(store, stubMembership{}, blobs, passthroughTx{}, &memEvents{}).Handle(
		t.Context(), userMember, objectID,
	)
	require.NoError(t, err)

	require.NoError(t, blobs.Put(t.Context(), got.Key, "image/jpeg", []byte("%PDF")))
	_, err = app.NewDownloadObject(store, stubMembership{}, stubDocuments{}, blobs).Handle(t.Context(), userMember, objectID)
	require.ErrorIs(t, err, domain.ErrObjectNotFound)

	_, err = app.NewCompleteObject(store, stubMembership{}, blobs, passthroughTx{}, &memEvents{}).Handle(
		t.Context(), userMember, objectID,
	)
	require.ErrorIs(t, err, domain.ErrObjectNotFound)
}

func TestCompletePNGAndRejectsMissingOrWrongSize(t *testing.T) {
	t.Parallel()
	png := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}
	store := newMemStore()
	blobs := newMemBlobs()
	reserved, err := app.NewReserveObject(store, blobs, stubIDs{}).Handle(
		t.Context(), apartmentA, domain.PurposeReadingPhoto(), "image/png", int64(len(png)),
	)
	require.NoError(t, err)
	require.NoError(t, blobs.Put(t.Context(), reserved.Object.Key, "image/png", png))
	got, err := app.NewCompleteObject(store, stubMembership{}, blobs, passthroughTx{}, &memEvents{}).Handle(
		t.Context(), userMember, objectID,
	)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusCommitted(), got.Status)
	dl, err := app.NewDownloadObject(store, stubMembership{}, stubDocuments{}, blobs).Handle(t.Context(), userMember, objectID)
	require.NoError(t, err)
	body, err := io.ReadAll(dl.Body)
	require.NoError(t, err)
	require.NoError(t, dl.Body.Close())
	assert.Equal(t, png, body)
	assert.Equal(t, "image/png", dl.ContentType)

	store = newMemStore()
	blobs = newMemBlobs()
	reserved, err = app.NewReserveObject(store, blobs, stubIDs{}).Handle(
		t.Context(), apartmentA, domain.PurposeReadingPhoto(), "image/jpeg", 4,
	)
	require.NoError(t, err)
	missing, err := app.NewCompleteObject(store, stubMembership{}, blobs, passthroughTx{}, &memEvents{}).Handle(
		t.Context(), userMember, objectID,
	)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusRejected(), missing.Status)

	store = newMemStore()
	blobs = newMemBlobs()
	reserved, err = app.NewReserveObject(store, blobs, stubIDs{}).Handle(
		t.Context(), apartmentA, domain.PurposeReadingPhoto(), "image/jpeg", 4,
	)
	require.NoError(t, err)
	require.NoError(t, blobs.Put(t.Context(), reserved.Object.Key, "image/jpeg", []byte{0xff, 0xd8, 0xff, 0x01, 0x02}))
	mismatch, err := app.NewCompleteObject(store, stubMembership{}, blobs, passthroughTx{}, &memEvents{}).Handle(
		t.Context(), userMember, objectID,
	)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusRejected(), mismatch.Status)
	assert.Contains(t, mismatch.RejectReason, "size")
}

func TestDocumentPDFCommitsAndDownloadAsksDocuments(t *testing.T) {
	t.Parallel()
	pdf := []byte("%PDF-1.4")
	store := newMemStore()
	blobs := newMemBlobs()
	reserved, err := app.NewReserveObject(store, blobs, stubIDs{}).Handle(
		t.Context(), apartmentA, domain.PurposeDocument(), "application/pdf", int64(len(pdf)),
	)
	require.NoError(t, err)
	require.NoError(t, blobs.Put(t.Context(), reserved.Object.Key, "application/pdf", pdf))
	got, err := app.NewCompleteObject(store, stubMembership{}, blobs, passthroughTx{}, &memEvents{}).Handle(
		t.Context(), userMember, objectID,
	)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusCommitted(), got.Status)

	dl, err := app.NewDownloadObject(store, stubMembership{}, stubDocuments{}, blobs).Handle(t.Context(), userMember, objectID)
	require.NoError(t, err)
	body, err := io.ReadAll(dl.Body)
	require.NoError(t, err)
	require.NoError(t, dl.Body.Close())
	assert.Equal(t, pdf, body)
	assert.Equal(t, "application/pdf", dl.ContentType)

	_, err = app.NewDownloadObject(store, stubMembership{}, stubDocuments{deny: true}, blobs).Handle(t.Context(), userMember, objectID)
	require.ErrorIs(t, err, domain.ErrNotMember)
}
