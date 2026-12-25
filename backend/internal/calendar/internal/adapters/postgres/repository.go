// Package postgres implements app.Store on the calendar database.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/adapters/postgres/sqlcgen"
	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/domain"
	platformpg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
)

var _ app.Store = (*Repository)(nil)

// Repository reads and writes the calendar projection.
type Repository struct {
	db sqlcgen.DBTX
}

func NewRepository(db sqlcgen.DBTX) *Repository {
	return &Repository{db: db}
}

func (r *Repository) queries(ctx context.Context) *sqlcgen.Queries {
	return sqlcgen.New(platformpg.DB(ctx, r.db))
}

func (r *Repository) UpsertApartment(ctx context.Context, apartmentID domain.ApartmentID) error {
	id, err := uuid.Parse(string(apartmentID))
	if err != nil {
		return domain.ErrInvalidApartmentID
	}
	if err := r.queries(ctx).UpsertApartment(ctx, id); err != nil {
		return fmt.Errorf("upsert apartment: %w", err)
	}
	return nil
}

func (r *Repository) ListApartments(ctx context.Context) ([]domain.ApartmentID, error) {
	rows, err := r.queries(ctx).ListApartments(ctx)
	if err != nil {
		return nil, fmt.Errorf("list apartments: %w", err)
	}
	out := make([]domain.ApartmentID, 0, len(rows))
	for _, id := range rows {
		out = append(out, domain.ApartmentID(id.String()))
	}
	return out, nil
}

func (r *Repository) UpsertMeter(ctx context.Context, apartmentID domain.ApartmentID, meterID domain.MeterID) error {
	apt, meter, err := parseAptMeter(apartmentID, meterID)
	if err != nil {
		return err
	}
	if err := r.queries(ctx).UpsertMeter(ctx, sqlcgen.UpsertMeterParams{MeterID: meter, ApartmentID: apt}); err != nil {
		return fmt.Errorf("upsert meter: %w", err)
	}
	return nil
}

func (r *Repository) ListMeters(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.MeterID, error) {
	apt, err := uuid.Parse(string(apartmentID))
	if err != nil {
		return nil, domain.ErrInvalidApartmentID
	}
	rows, err := r.queries(ctx).ListMeters(ctx, apt)
	if err != nil {
		return nil, fmt.Errorf("list meters: %w", err)
	}
	out := make([]domain.MeterID, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.MeterID(row.MeterID.String()))
	}
	return out, nil
}

func (r *Repository) GetMeter(ctx context.Context, meterID domain.MeterID) (domain.ApartmentID, error) {
	id, err := uuid.Parse(string(meterID))
	if err != nil {
		return "", domain.ErrInvalidMeterID
	}
	row, err := r.queries(ctx).GetMeter(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", app.ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("get meter: %w", err)
	}
	return domain.ApartmentID(row.ApartmentID.String()), nil
}

func (r *Repository) UpsertCommittedReading(ctx context.Context, meterID domain.MeterID, month domain.Month) error {
	id, err := uuid.Parse(string(meterID))
	if err != nil {
		return domain.ErrInvalidMeterID
	}
	if err := r.queries(ctx).UpsertCommittedReading(ctx, sqlcgen.UpsertCommittedReadingParams{MeterID: id, Month: string(month)}); err != nil {
		return fmt.Errorf("upsert reading: %w", err)
	}
	return nil
}

func (r *Repository) HasCommittedReading(ctx context.Context, meterID domain.MeterID, month domain.Month) (bool, error) {
	id, err := uuid.Parse(string(meterID))
	if err != nil {
		return false, domain.ErrInvalidMeterID
	}
	ok, err := r.queries(ctx).HasCommittedReading(ctx, sqlcgen.HasCommittedReadingParams{MeterID: id, Month: string(month)})
	if err != nil {
		return false, fmt.Errorf("has reading: %w", err)
	}
	return ok, nil
}

func (r *Repository) UpsertSettledPayment(ctx context.Context, apartmentID domain.ApartmentID, month domain.Month) error {
	id, err := uuid.Parse(string(apartmentID))
	if err != nil {
		return domain.ErrInvalidApartmentID
	}
	if err := r.queries(ctx).UpsertSettledPayment(ctx, sqlcgen.UpsertSettledPaymentParams{ApartmentID: id, Month: string(month)}); err != nil {
		return fmt.Errorf("upsert payment: %w", err)
	}
	return nil
}

func (r *Repository) HasSettledPayment(ctx context.Context, apartmentID domain.ApartmentID, month domain.Month) (bool, error) {
	id, err := uuid.Parse(string(apartmentID))
	if err != nil {
		return false, domain.ErrInvalidApartmentID
	}
	ok, err := r.queries(ctx).HasSettledPayment(ctx, sqlcgen.HasSettledPaymentParams{ApartmentID: id, Month: string(month)})
	if err != nil {
		return false, fmt.Errorf("has payment: %w", err)
	}
	return ok, nil
}

func (r *Repository) UpsertDocumentFact(ctx context.Context, fact domain.DocumentFact) error {
	doc, err := uuid.Parse(string(fact.DocumentID))
	if err != nil {
		return domain.ErrInvalidDocumentID
	}
	apt, err := uuid.Parse(string(fact.ApartmentID))
	if err != nil {
		return domain.ErrInvalidApartmentID
	}
	author, err := uuid.Parse(string(fact.AuthorUserID))
	if err != nil {
		return domain.ErrInvalidUserID
	}
	if err := r.queries(ctx).UpsertDocumentFact(ctx, sqlcgen.UpsertDocumentFactParams{
		DocumentID: doc, ApartmentID: apt, ExpiresOn: optionalDate(fact.ExpiresOn),
		Visibility: fact.Visibility, AuthorUserID: author, AuthorRole: string(fact.AuthorRole),
		TenantGeneration: int32(fact.TenantGeneration), Deleted: fact.Deleted, //nolint:gosec // generation starts at 1
	}); err != nil {
		return fmt.Errorf("upsert document: %w", err)
	}
	return nil
}

func (r *Repository) GetDocumentFact(ctx context.Context, documentID domain.DocumentID) (domain.DocumentFact, error) {
	id, err := uuid.Parse(string(documentID))
	if err != nil {
		return domain.DocumentFact{}, domain.ErrInvalidDocumentID
	}
	row, err := r.queries(ctx).GetDocumentFact(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.DocumentFact{}, app.ErrNotFound
	}
	if err != nil {
		return domain.DocumentFact{}, fmt.Errorf("get document: %w", err)
	}
	return domain.DocumentFact{
		DocumentID: documentID, ApartmentID: domain.ApartmentID(row.ApartmentID.String()),
		ExpiresOn: dateOf(row.ExpiresOn), Visibility: row.Visibility,
		AuthorUserID: domain.UserID(row.AuthorUserID.String()), AuthorRole: domain.Role(row.AuthorRole),
		TenantGeneration: int(row.TenantGeneration), Deleted: row.Deleted,
	}, nil
}

func (r *Repository) InsertTask(ctx context.Context, task domain.Task) error {
	id, err := uuid.Parse(string(task.ID))
	if err != nil {
		return domain.ErrInvalidTaskID
	}
	apt, err := uuid.Parse(string(task.ApartmentID))
	if err != nil {
		return domain.ErrInvalidApartmentID
	}
	due, err := parseDay(task.DueOn)
	if err != nil {
		return err
	}
	if err := r.queries(ctx).InsertTask(ctx, sqlcgen.InsertTaskParams{
		ID: id, ApartmentID: apt, Kind: string(task.Kind), Status: string(task.Status),
		Month: optionalMonth(task.Month), DueOn: due, MeterID: optionalUUID(string(task.MeterID)),
		DocumentID: optionalUUID(string(task.DocumentID)), Title: task.Title,
	}); err != nil {
		return fmt.Errorf("insert task: %w", err)
	}
	return nil
}

func (r *Repository) GetTask(ctx context.Context, id domain.TaskID) (domain.Task, error) {
	parsed, err := uuid.Parse(string(id))
	if err != nil {
		return domain.Task{}, domain.ErrInvalidTaskID
	}
	row, err := r.queries(ctx).GetTask(ctx, parsed)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Task{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Task{}, fmt.Errorf("get task: %w", err)
	}
	return taskFrom(row.ID, row.ApartmentID, row.Kind, row.Status, row.Month, row.DueOn, row.MeterID, row.DocumentID, row.Title), nil
}

func (r *Repository) GetReadingTask(ctx context.Context, apartmentID domain.ApartmentID, meterID domain.MeterID, month domain.Month) (domain.Task, error) {
	apt, meter, err := parseAptMeter(apartmentID, meterID)
	if err != nil {
		return domain.Task{}, err
	}
	monthRaw := string(month)
	row, err := r.queries(ctx).GetReadingTask(ctx, sqlcgen.GetReadingTaskParams{
		ApartmentID: apt, MeterID: pgtype.UUID{Bytes: meter, Valid: true}, Month: &monthRaw,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Task{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Task{}, fmt.Errorf("get reading task: %w", err)
	}
	return taskFrom(row.ID, row.ApartmentID, row.Kind, row.Status, row.Month, row.DueOn, row.MeterID, row.DocumentID, row.Title), nil
}

func (r *Repository) GetPaymentTask(ctx context.Context, apartmentID domain.ApartmentID, month domain.Month) (domain.Task, error) {
	apt, err := uuid.Parse(string(apartmentID))
	if err != nil {
		return domain.Task{}, domain.ErrInvalidApartmentID
	}
	monthRaw := string(month)
	row, err := r.queries(ctx).GetPaymentTask(ctx, sqlcgen.GetPaymentTaskParams{ApartmentID: apt, Month: &monthRaw})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Task{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Task{}, fmt.Errorf("get payment task: %w", err)
	}
	return taskFrom(row.ID, row.ApartmentID, row.Kind, row.Status, row.Month, row.DueOn, row.MeterID, row.DocumentID, row.Title), nil
}

func (r *Repository) GetDocumentTask(ctx context.Context, documentID domain.DocumentID) (domain.Task, error) {
	id, err := uuid.Parse(string(documentID))
	if err != nil {
		return domain.Task{}, domain.ErrInvalidDocumentID
	}
	row, err := r.queries(ctx).GetDocumentTask(ctx, pgtype.UUID{Bytes: id, Valid: true})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Task{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Task{}, fmt.Errorf("get document task: %w", err)
	}
	return taskFrom(row.ID, row.ApartmentID, row.Kind, row.Status, row.Month, row.DueOn, row.MeterID, row.DocumentID, row.Title), nil
}

func (r *Repository) ListMonthTasks(ctx context.Context, apartmentID domain.ApartmentID, month domain.Month) ([]domain.Task, error) {
	apt, err := uuid.Parse(string(apartmentID))
	if err != nil {
		return nil, domain.ErrInvalidApartmentID
	}
	monthRaw := string(month)
	rows, err := r.queries(ctx).ListMonthTasks(ctx, sqlcgen.ListMonthTasksParams{ApartmentID: apt, Month: &monthRaw})
	if err != nil {
		return nil, fmt.Errorf("list month tasks: %w", err)
	}
	out := make([]domain.Task, 0, len(rows))
	for i := range rows {
		row := rows[i]
		out = append(out, taskFrom(row.ID, row.ApartmentID, row.Kind, row.Status, row.Month, row.DueOn, row.MeterID, row.DocumentID, row.Title))
	}
	return out, nil
}

func (r *Repository) CloseTask(ctx context.Context, id domain.TaskID) error {
	parsed, err := uuid.Parse(string(id))
	if err != nil {
		return domain.ErrInvalidTaskID
	}
	if err := r.queries(ctx).CloseTask(ctx, parsed); err != nil {
		return fmt.Errorf("close task: %w", err)
	}
	return nil
}

func (r *Repository) RescheduleDocumentTask(ctx context.Context, id domain.TaskID, month domain.Month, dueOn domain.Date) error {
	parsed, err := uuid.Parse(string(id))
	if err != nil {
		return domain.ErrInvalidTaskID
	}
	due, err := parseDay(dueOn)
	if err != nil {
		return err
	}
	if err := r.queries(ctx).RescheduleDocumentTask(ctx, sqlcgen.RescheduleDocumentTaskParams{
		ID: parsed, Month: optionalMonth(month), DueOn: due,
	}); err != nil {
		return fmt.Errorf("reschedule document task: %w", err)
	}
	return nil
}

func (r *Repository) ListOpenDueTasks(ctx context.Context, from, to domain.Date) ([]domain.Task, error) {
	start, err := parseDay(from)
	if err != nil {
		return nil, err
	}
	end, err := parseDay(to)
	if err != nil {
		return nil, err
	}
	rows, err := r.queries(ctx).ListOpenDueTasks(ctx, sqlcgen.ListOpenDueTasksParams{DueOn: start, DueOn_2: end})
	if err != nil {
		return nil, fmt.Errorf("list due tasks: %w", err)
	}
	out := make([]domain.Task, 0, len(rows))
	for i := range rows {
		row := rows[i]
		out = append(out, taskFrom(row.ID, row.ApartmentID, row.Kind, row.Status, row.Month, row.DueOn, row.MeterID, row.DocumentID, row.Title))
	}
	return out, nil
}

func (r *Repository) ListOpenReadingTasks(ctx context.Context) ([]domain.Task, error) {
	rows, err := r.queries(ctx).ListOpenReadingTasks(ctx)
	if err != nil {
		return nil, fmt.Errorf("list open reading tasks: %w", err)
	}
	out := make([]domain.Task, 0, len(rows))
	for i := range rows {
		row := rows[i]
		out = append(out, taskFrom(row.ID, row.ApartmentID, row.Kind, row.Status, row.Month, row.DueOn, row.MeterID, row.DocumentID, row.Title))
	}
	return out, nil
}

func parseAptMeter(apartmentID domain.ApartmentID, meterID domain.MeterID) (uuid.UUID, uuid.UUID, error) {
	apt, err := uuid.Parse(string(apartmentID))
	if err != nil {
		return uuid.Nil, uuid.Nil, domain.ErrInvalidApartmentID
	}
	meter, err := uuid.Parse(string(meterID))
	if err != nil {
		return uuid.Nil, uuid.Nil, domain.ErrInvalidMeterID
	}
	return apt, meter, nil
}

func taskFrom(
	id, apartmentID uuid.UUID,
	kind, status string,
	month *string,
	due time.Time,
	meterID, documentID pgtype.UUID,
	title string,
) domain.Task {
	task := domain.Task{
		ID: domain.TaskID(id.String()), ApartmentID: domain.ApartmentID(apartmentID.String()),
		Kind: domain.Kind(kind), Status: domain.Status(status), DueOn: domain.Date(due.Format("2006-01-02")), Title: title,
	}
	if month != nil {
		task.Month = domain.Month(*month)
	}
	if meterID.Valid {
		task.MeterID = domain.MeterID(uuid.UUID(meterID.Bytes).String())
	}
	if documentID.Valid {
		task.DocumentID = domain.DocumentID(uuid.UUID(documentID.Bytes).String())
	}
	return task
}

func optionalMonth(month domain.Month) *string {
	if month == "" {
		return nil
	}
	raw := string(month)
	return &raw
}

func optionalUUID(raw string) pgtype.UUID {
	if raw == "" {
		return pgtype.UUID{}
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: id, Valid: true}
}

func optionalDate(day domain.Date) pgtype.Date {
	if day == "" {
		return pgtype.Date{}
	}
	parsed, err := time.Parse("2006-01-02", string(day))
	if err != nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: parsed, Valid: true}
}

func dateOf(day pgtype.Date) domain.Date {
	if !day.Valid {
		return ""
	}
	return domain.Date(day.Time.Format("2006-01-02"))
}

func parseDay(day domain.Date) (time.Time, error) {
	parsed, err := time.Parse("2006-01-02", string(day))
	if err != nil {
		return time.Time{}, domain.ErrInvalidDate
	}
	return parsed, nil
}
