package app_test

import (
	"bytes"
	"context"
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

func (s *memStore) MarkCommitted(_ context.Context, id domain.ObjectID, size int64, sha256 string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	obj := s.objs[id]
	obj.Status = domain.StatusCommitted()
	obj.ActualSize = size
	obj.SHA256 = sha256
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

func (b *memBlobs) Open(ctx context.Context, key string) (io.ReadCloser, string, error) {
	body, err := b.Get(ctx, key)
	if err != nil {
		return nil, "", err
	}
	return io.NopCloser(bytes.NewReader(body)), "", nil
}

func (b *memBlobs) Put(key string, body []byte) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.data[key] = append([]byte(nil), body...)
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
	blobs.Put(reserved.Object.Key, jpeg)

	got, err := app.NewCompleteObject(store, stubMembership{}, blobs, passthroughTx{}, events).Handle(t.Context(), userMember, objectID)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusCommitted(), got.Status)
	require.Len(t, events.committed, 1)

	dl, err := app.NewDownloadObject(store, stubMembership{}, blobs).Handle(t.Context(), userMember, objectID)
	require.NoError(t, err)
	body, err := io.ReadAll(dl.Body)
	require.NoError(t, err)
	require.NoError(t, dl.Body.Close())
	assert.Equal(t, jpeg, body)

	_, err = app.NewDownloadObject(store, stubMembership{}, blobs).Handle(t.Context(), userOut, objectID)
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
	blobs.Put(reserved.Object.Key, []byte("%PDF"))

	got, err := app.NewCompleteObject(store, stubMembership{}, blobs, passthroughTx{}, events).Handle(t.Context(), userMember, objectID)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusRejected(), got.Status)
	assert.Contains(t, got.RejectReason, "JPEG or PNG")
	require.Len(t, events.rejected, 1)

	_, err = app.NewDownloadObject(store, stubMembership{}, blobs).Handle(t.Context(), userMember, objectID)
	require.ErrorIs(t, err, domain.ErrObjectNotFound)
}
