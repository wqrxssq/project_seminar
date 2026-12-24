package app_test

import (
	"context"
	"sync"

	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/domain"
)

type memStore struct {
	mu      sync.Mutex
	meters  map[domain.MeterID]domain.Meter
	reads   map[string]domain.Reading
	uploads map[string]domain.Reading
	byObj   map[domain.ObjectID]string
}

func newMemStore() *memStore {
	return &memStore{
		meters:  make(map[domain.MeterID]domain.Meter),
		reads:   make(map[string]domain.Reading),
		uploads: make(map[string]domain.Reading),
		byObj:   make(map[domain.ObjectID]string),
	}
}

func readingKey(meterID domain.MeterID, month domain.Month) string {
	return string(meterID) + "/" + string(month)
}

func (s *memStore) InsertMeter(_ context.Context, meter domain.Meter) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.meters[meter.ID] = meter
	return nil
}

func (s *memStore) ListMeters(_ context.Context, apartmentID domain.ApartmentID) ([]domain.Meter, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]domain.Meter, 0)
	for _, m := range s.meters {
		if m.ApartmentID == apartmentID {
			out = append(out, m)
		}
	}
	return out, nil
}

func (s *memStore) GetMeter(_ context.Context, apartmentID domain.ApartmentID, meterID domain.MeterID) (domain.Meter, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.meters[meterID]
	if !ok || m.ApartmentID != apartmentID {
		return domain.Meter{}, app.ErrNotFound
	}
	return m, nil
}

func (s *memStore) ListReadings(_ context.Context, meterID domain.MeterID) ([]domain.Reading, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]domain.Reading, 0)
	for _, r := range s.reads {
		if r.MeterID == meterID {
			out = append(out, r)
		}
	}
	return out, nil
}

func (s *memStore) GetReading(_ context.Context, meterID domain.MeterID, month domain.Month) (domain.Reading, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.reads[readingKey(meterID, month)]
	if !ok {
		return domain.Reading{}, app.ErrNotFound
	}
	return r, nil
}

func (s *memStore) UpsertReading(_ context.Context, reading domain.Reading) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reads[readingKey(reading.MeterID, reading.Month)] = reading
	return nil
}

func (s *memStore) UpsertUpload(_ context.Context, reading domain.Reading) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := readingKey(reading.MeterID, reading.Month)
	if prev, ok := s.uploads[key]; ok {
		delete(s.byObj, prev.PhotoObjectID)
	}
	s.uploads[key] = reading
	s.byObj[reading.PhotoObjectID] = key
	return nil
}

func (s *memStore) GetUploadByObject(_ context.Context, objectID domain.ObjectID) (domain.Reading, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key, ok := s.byObj[objectID]
	if !ok {
		return domain.Reading{}, app.ErrNotFound
	}
	return s.uploads[key], nil
}

func (s *memStore) DeleteUpload(_ context.Context, meterID domain.MeterID, month domain.Month) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := readingKey(meterID, month)
	if prev, ok := s.uploads[key]; ok {
		delete(s.byObj, prev.PhotoObjectID)
		delete(s.uploads, key)
	}
	return nil
}

func (s *memStore) DeleteUploadByObject(_ context.Context, objectID domain.ObjectID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key, ok := s.byObj[objectID]
	if !ok {
		return nil
	}
	delete(s.uploads, key)
	delete(s.byObj, objectID)
	return nil
}

type stubMembership struct {
	roles   map[string]domain.Role
	members map[domain.ApartmentID][]domain.Member
	authErr error
}

func (s stubMembership) Authorize(_ context.Context, apartmentID domain.ApartmentID, userID domain.UserID) (domain.Role, error) {
	if s.authErr != nil {
		return "", s.authErr
	}
	role, ok := s.roles[string(apartmentID)+"/"+string(userID)]
	if !ok {
		return "", domain.ErrNotMember
	}
	return role, nil
}

func (s stubMembership) ListMembers(_ context.Context, apartmentID domain.ApartmentID) ([]domain.Member, error) {
	return s.members[apartmentID], nil
}

type stubMedia struct {
	objectID domain.ObjectID
	err      error
}

func (s stubMedia) ReservePhoto(context.Context, domain.ApartmentID, domain.PhotoIntent) (app.ReservedPhoto, error) {
	if s.err != nil {
		return app.ReservedPhoto{}, s.err
	}
	return app.ReservedPhoto{
		ObjectID: s.objectID,
		Upload:   app.PresignedUpload{Method: "PUT", URL: "http://s3.example/put", Headers: map[string]string{"Content-Type": "image/jpeg"}},
	}, nil
}

type stubIDs struct{ id domain.MeterID }

func (s stubIDs) NewMeterID() domain.MeterID { return s.id }

type passthroughTx struct{}

func (passthroughTx) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type memEvents struct {
	meters   []domain.Meter
	readings []domain.Reading
}

func (e *memEvents) MeterRegistered(_ context.Context, meter domain.Meter) error {
	e.meters = append(e.meters, meter)
	return nil
}

func (e *memEvents) ReadingCommitted(_ context.Context, _ domain.ApartmentID, reading domain.Reading) error {
	e.readings = append(e.readings, reading)
	return nil
}
