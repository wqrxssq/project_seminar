package app_test

import (
	"context"
	"sync"

	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/domain"
)

type memStore struct {
	mu   sync.Mutex
	rows map[domain.DocumentID]domain.Document
}

func newMemStore() *memStore {
	return &memStore{rows: map[domain.DocumentID]domain.Document{}}
}

func (s *memStore) Insert(_ context.Context, doc domain.Document) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rows[doc.ID] = doc
	return nil
}

func (s *memStore) Get(_ context.Context, apartmentID domain.ApartmentID, id domain.DocumentID) (domain.Document, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, ok := s.rows[id]
	if !ok || doc.ApartmentID != apartmentID {
		return domain.Document{}, app.ErrNotFound
	}
	return doc, nil
}

func (s *memStore) GetByObject(_ context.Context, objectID domain.ObjectID) (domain.Document, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id := range s.rows {
		doc := s.rows[id]
		if doc.ObjectID == objectID {
			return doc, nil
		}
	}
	return domain.Document{}, app.ErrNotFound
}

func (s *memStore) ListAvailable(_ context.Context, apartmentID domain.ApartmentID) ([]domain.Document, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]domain.Document, 0)
	for id := range s.rows {
		doc := s.rows[id]
		if doc.ApartmentID == apartmentID && !doc.Deleted && doc.Status == domain.StatusAvailable {
			out = append(out, doc)
		}
	}
	return out, nil
}

func (s *memStore) MarkAvailable(_ context.Context, objectID domain.ObjectID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id := range s.rows {
		doc := s.rows[id]
		if doc.ObjectID == objectID && !doc.Deleted && doc.Status == domain.StatusAwaiting {
			doc.Status = domain.StatusAvailable
			s.rows[id] = doc
		}
	}
	return nil
}

func (s *memStore) DeleteByObject(_ context.Context, objectID domain.ObjectID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id := range s.rows {
		doc := s.rows[id]
		if doc.ObjectID == objectID && doc.Status == domain.StatusAwaiting {
			doc.Deleted = true
			s.rows[id] = doc
		}
	}
	return nil
}

func (s *memStore) MarkDeleted(_ context.Context, apartmentID domain.ApartmentID, id domain.DocumentID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, ok := s.rows[id]
	if !ok || doc.ApartmentID != apartmentID {
		return app.ErrNotFound
	}
	doc.Deleted = true
	s.rows[id] = doc
	return nil
}

type stubMembership struct {
	access map[string]app.Access
}

func (s stubMembership) Authorize(_ context.Context, apartmentID domain.ApartmentID, userID domain.UserID) (app.Access, error) {
	got, ok := s.access[string(apartmentID)+"/"+string(userID)]
	if !ok {
		return app.Access{}, domain.ErrNotMember
	}
	return got, nil
}

type stubMedia struct{ id domain.ObjectID }

func (s stubMedia) ReserveDocument(_ context.Context, _ domain.ApartmentID, _ domain.FileIntent) (app.ReservedFile, error) {
	return app.ReservedFile{ObjectID: s.id, Upload: app.PresignedUpload{Method: "PUT", URL: "http://s3/put"}}, nil
}

type stubIDs struct{ id domain.DocumentID }

func (s stubIDs) NewDocumentID() domain.DocumentID { return s.id }

type memEvents struct {
	dated []domain.Document
}

func (e *memEvents) DocumentDated(_ context.Context, doc domain.Document) error {
	e.dated = append(e.dated, doc)
	return nil
}

type passthroughTx struct{}

func (passthroughTx) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}
