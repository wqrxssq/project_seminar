package app_test

import (
	"context"
	"sync"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/payments/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/payments/internal/domain"
)

type memStore struct {
	mu       sync.Mutex
	payments map[string]domain.Payment
	uploads  map[domain.ObjectID]app.Upload
}

func newMemStore() *memStore {
	return &memStore{
		payments: map[string]domain.Payment{},
		uploads:  map[domain.ObjectID]app.Upload{},
	}
}

func payKey(apartmentID domain.ApartmentID, month domain.Month) string {
	return string(apartmentID) + "/" + string(month)
}

func (s *memStore) GetPayment(_ context.Context, apartmentID domain.ApartmentID, month domain.Month) (domain.Payment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	got, ok := s.payments[payKey(apartmentID, month)]
	if !ok {
		return domain.Payment{}, app.ErrNotFound
	}
	return got, nil
}

func (s *memStore) UpsertPayment(_ context.Context, payment domain.Payment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.payments[payKey(payment.ApartmentID, payment.Month)] = payment
	return nil
}

func (s *memStore) UpsertUpload(_ context.Context, apartmentID domain.ApartmentID, month domain.Month, objectID domain.ObjectID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.uploads[objectID] = app.Upload{ApartmentID: apartmentID, Month: month, ObjectID: objectID}
	return nil
}

func (s *memStore) GetUploadByObject(_ context.Context, objectID domain.ObjectID) (app.Upload, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	got, ok := s.uploads[objectID]
	if !ok {
		return app.Upload{}, app.ErrNotFound
	}
	return got, nil
}

func (s *memStore) DeleteUploadByObject(_ context.Context, objectID domain.ObjectID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.uploads, objectID)
	return nil
}

type stubMembership struct {
	roles   map[string]domain.Role
	members map[domain.ApartmentID][]domain.Member
}

func (s stubMembership) Authorize(_ context.Context, apartmentID domain.ApartmentID, userID domain.UserID) (domain.Role, error) {
	role, ok := s.roles[string(apartmentID)+"/"+string(userID)]
	if !ok {
		return "", domain.ErrNotMember
	}
	return role, nil
}

func (s stubMembership) ListMembers(_ context.Context, apartmentID domain.ApartmentID) ([]domain.Member, error) {
	return s.members[apartmentID], nil
}

type stubMedia struct{ id domain.ObjectID }

func (s stubMedia) ReserveReceipt(_ context.Context, _ domain.ApartmentID, _ domain.FileIntent) (app.ReservedFile, error) {
	return app.ReservedFile{ObjectID: s.id, Upload: app.PresignedUpload{Method: "PUT", URL: "http://s3/put"}}, nil
}

type memEvents struct {
	settled []domain.Payment
}

func (e *memEvents) PaymentSettled(_ context.Context, payment domain.Payment) error {
	e.settled = append(e.settled, payment)
	return nil
}

type frozenClock struct{}

func (frozenClock) Now() time.Time { return time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC) }

type passthroughTx struct{}

func (passthroughTx) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}
