package app_test

import (
	"context"
	"sync"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/domain"
)

type memStore struct {
	mu         sync.Mutex
	apartments map[domain.ApartmentID]struct{}
	meters     map[domain.MeterID]domain.ApartmentID
	readings   map[string]struct{}
	payments   map[string]struct{}
	docs       map[domain.DocumentID]domain.DocumentFact
	tasks      map[domain.TaskID]domain.Task
}

func newMemStore() *memStore {
	return &memStore{
		apartments: map[domain.ApartmentID]struct{}{},
		meters:     map[domain.MeterID]domain.ApartmentID{},
		readings:   map[string]struct{}{},
		payments:   map[string]struct{}{},
		docs:       map[domain.DocumentID]domain.DocumentFact{},
		tasks:      map[domain.TaskID]domain.Task{},
	}
}

func readingKey(meterID domain.MeterID, month domain.Month) string {
	return string(meterID) + "/" + string(month)
}

func paymentKey(apartmentID domain.ApartmentID, month domain.Month) string {
	return string(apartmentID) + "/" + string(month)
}

func (s *memStore) UpsertApartment(_ context.Context, apartmentID domain.ApartmentID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.apartments[apartmentID] = struct{}{}
	return nil
}

func (s *memStore) ListApartments(_ context.Context) ([]domain.ApartmentID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]domain.ApartmentID, 0, len(s.apartments))
	for id := range s.apartments {
		out = append(out, id)
	}
	return out, nil
}

func (s *memStore) UpsertMeter(_ context.Context, apartmentID domain.ApartmentID, meterID domain.MeterID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.meters[meterID] = apartmentID
	return nil
}

func (s *memStore) ListMeters(_ context.Context, apartmentID domain.ApartmentID) ([]domain.MeterID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]domain.MeterID, 0)
	for id, apt := range s.meters {
		if apt == apartmentID {
			out = append(out, id)
		}
	}
	return out, nil
}

func (s *memStore) GetMeter(_ context.Context, meterID domain.MeterID) (domain.ApartmentID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	apt, ok := s.meters[meterID]
	if !ok {
		return "", app.ErrNotFound
	}
	return apt, nil
}

func (s *memStore) UpsertCommittedReading(_ context.Context, meterID domain.MeterID, month domain.Month) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.readings[readingKey(meterID, month)] = struct{}{}
	return nil
}

func (s *memStore) HasCommittedReading(_ context.Context, meterID domain.MeterID, month domain.Month) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.readings[readingKey(meterID, month)]
	return ok, nil
}

func (s *memStore) UpsertSettledPayment(_ context.Context, apartmentID domain.ApartmentID, month domain.Month) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.payments[paymentKey(apartmentID, month)] = struct{}{}
	return nil
}

func (s *memStore) HasSettledPayment(_ context.Context, apartmentID domain.ApartmentID, month domain.Month) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.payments[paymentKey(apartmentID, month)]
	return ok, nil
}

func (s *memStore) UpsertDocumentFact(_ context.Context, fact domain.DocumentFact) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.docs[fact.DocumentID] = fact
	return nil
}

func (s *memStore) GetDocumentFact(_ context.Context, documentID domain.DocumentID) (domain.DocumentFact, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fact, ok := s.docs[documentID]
	if !ok {
		return domain.DocumentFact{}, app.ErrNotFound
	}
	return fact, nil
}

func (s *memStore) InsertTask(_ context.Context, task domain.Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tasks[task.ID] = task
	return nil
}

func (s *memStore) GetTask(_ context.Context, id domain.TaskID) (domain.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	task, ok := s.tasks[id]
	if !ok {
		return domain.Task{}, app.ErrNotFound
	}
	return task, nil
}

func (s *memStore) GetReadingTask(_ context.Context, apartmentID domain.ApartmentID, meterID domain.MeterID, month domain.Month) (domain.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id := range s.tasks {
		task := s.tasks[id]
		if task.Kind == domain.KindReading && task.ApartmentID == apartmentID && task.MeterID == meterID && task.Month == month {
			return task, nil
		}
	}
	return domain.Task{}, app.ErrNotFound
}

func (s *memStore) GetPaymentTask(_ context.Context, apartmentID domain.ApartmentID, month domain.Month) (domain.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id := range s.tasks {
		task := s.tasks[id]
		if task.Kind == domain.KindPayment && task.ApartmentID == apartmentID && task.Month == month {
			return task, nil
		}
	}
	return domain.Task{}, app.ErrNotFound
}

func (s *memStore) GetDocumentTask(_ context.Context, documentID domain.DocumentID) (domain.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id := range s.tasks {
		task := s.tasks[id]
		if task.Kind == domain.KindDocument && task.DocumentID == documentID {
			return task, nil
		}
	}
	return domain.Task{}, app.ErrNotFound
}

func (s *memStore) ListMonthTasks(_ context.Context, apartmentID domain.ApartmentID, month domain.Month) ([]domain.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]domain.Task, 0)
	for id := range s.tasks {
		task := s.tasks[id]
		if task.ApartmentID != apartmentID || task.Kind == domain.KindDocument {
			continue
		}
		if task.Month == month || (task.Kind == domain.KindMaintenance && domain.MonthOf(task.DueOn) == month) {
			out = append(out, task)
		}
	}
	return out, nil
}

func (s *memStore) CloseTask(_ context.Context, id domain.TaskID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	task, ok := s.tasks[id]
	if !ok {
		return app.ErrNotFound
	}
	task.Status = domain.StatusClosed
	s.tasks[id] = task
	return nil
}

func (s *memStore) RescheduleDocumentTask(_ context.Context, id domain.TaskID, month domain.Month, dueOn domain.Date) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	task, ok := s.tasks[id]
	if !ok {
		return app.ErrNotFound
	}
	task.Status = domain.StatusOpen
	task.Month = month
	task.DueOn = dueOn
	s.tasks[id] = task
	return nil
}

func (s *memStore) ListOpenDueTasks(_ context.Context, from, to domain.Date) ([]domain.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]domain.Task, 0)
	for id := range s.tasks {
		task := s.tasks[id]
		if task.Status == domain.StatusOpen && task.DueOn >= from && task.DueOn <= to {
			out = append(out, task)
		}
	}
	return out, nil
}

func (s *memStore) ListOpenReadingTasks(_ context.Context) ([]domain.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]domain.Task, 0)
	for id := range s.tasks {
		task := s.tasks[id]
		if task.Kind == domain.KindReading && task.Status == domain.StatusOpen {
			out = append(out, task)
		}
	}
	return out, nil
}

type stubMembership struct {
	roles      map[string]domain.Role
	members    []domain.Member
	generation int
}

func (s stubMembership) Authorize(_ context.Context, apartmentID domain.ApartmentID, userID domain.UserID) (domain.Role, error) {
	role, ok := s.roles[string(apartmentID)+"/"+string(userID)]
	if !ok {
		return "", domain.ErrNotMember
	}
	return role, nil
}

func (s stubMembership) ListMembers(context.Context, domain.ApartmentID) ([]domain.Member, int, error) {
	gen := s.generation
	if gen == 0 {
		gen = 1
	}
	return s.members, gen, nil
}

type stubApartments struct {
	missing map[domain.ApartmentID]struct{}
}

type stubCatalog struct {
	ids []domain.ApartmentID
}

func (s stubCatalog) ListActive(context.Context) ([]domain.ApartmentID, error) {
	return s.ids, nil
}

func (s stubApartments) Lookup(_ context.Context, _ domain.UserID, apartmentID domain.ApartmentID) error {
	if _, ok := s.missing[apartmentID]; ok {
		return domain.ErrApartmentNotFound
	}
	return domain.ErrNotMember
}

type seqIDs struct {
	n int
}

func (s *seqIDs) NewTaskID() domain.TaskID {
	s.n++
	return domain.TaskID("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa" + string(rune('0'+s.n)))
}

type frozenClock struct{ today domain.Date }

func (c frozenClock) Today() domain.Date { return c.today }
func (c frozenClock) Now() time.Time     { return time.Time{} }

type passthroughTx struct{}

func (passthroughTx) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type memEvents struct {
	dues      []app.TaskDue
	completed []app.MaintenanceCompleted
}

func (e *memEvents) TaskDue(_ context.Context, due app.TaskDue) error {
	e.dues = append(e.dues, due)
	return nil
}

func (e *memEvents) MaintenanceCompleted(_ context.Context, done app.MaintenanceCompleted) error {
	e.completed = append(e.completed, done)
	return nil
}
