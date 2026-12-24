// Package postgres implements app.Store on the metering database.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/adapters/postgres/sqlcgen"
	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/domain"
	platformpg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
)

var _ app.Store = (*Repository)(nil)

// Repository reads and writes meters and readings.
type Repository struct {
	db sqlcgen.DBTX
}

func NewRepository(db sqlcgen.DBTX) *Repository {
	return &Repository{db: db}
}

func (r *Repository) queries(ctx context.Context) *sqlcgen.Queries {
	return sqlcgen.New(platformpg.DB(ctx, r.db))
}

func (r *Repository) InsertMeter(ctx context.Context, meter domain.Meter) error {
	id, apt, err := parseMeterIDs(meter.ID, meter.ApartmentID)
	if err != nil {
		return err
	}
	if err := r.queries(ctx).InsertMeter(ctx, sqlcgen.InsertMeterParams{
		ID: id, ApartmentID: apt, Kind: string(meter.Kind), Name: meter.Name,
	}); err != nil {
		return fmt.Errorf("insert meter: %w", err)
	}
	return nil
}

func (r *Repository) ListMeters(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Meter, error) {
	apt, err := uuid.Parse(string(apartmentID))
	if err != nil {
		return nil, domain.ErrInvalidApartmentID
	}
	rows, err := r.queries(ctx).ListMeters(ctx, apt)
	if err != nil {
		return nil, fmt.Errorf("list meters: %w", err)
	}
	out := make([]domain.Meter, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.Meter{
			ID: domain.MeterID(row.ID.String()), ApartmentID: apartmentID,
			Kind: domain.Kind(row.Kind), Name: row.Name,
		})
	}
	return out, nil
}

func (r *Repository) GetMeter(ctx context.Context, apartmentID domain.ApartmentID, meterID domain.MeterID) (domain.Meter, error) {
	id, apt, err := parseMeterIDs(meterID, apartmentID)
	if err != nil {
		return domain.Meter{}, err
	}
	row, err := r.queries(ctx).GetMeter(ctx, sqlcgen.GetMeterParams{ID: id, ApartmentID: apt})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Meter{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Meter{}, fmt.Errorf("get meter: %w", err)
	}
	return domain.Meter{
		ID: meterID, ApartmentID: apartmentID, Kind: domain.Kind(row.Kind), Name: row.Name,
	}, nil
}

func (r *Repository) ListReadings(ctx context.Context, meterID domain.MeterID) ([]domain.Reading, error) {
	id, err := uuid.Parse(string(meterID))
	if err != nil {
		return nil, domain.ErrInvalidMeterID
	}
	rows, err := r.queries(ctx).ListReadings(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("list readings: %w", err)
	}
	out := make([]domain.Reading, 0, len(rows))
	for _, row := range rows {
		out = append(out, readingFrom(row.MeterID, row.Month, row.Value, row.ReadOn, row.PhotoObjectID))
	}
	return out, nil
}

func (r *Repository) GetReading(ctx context.Context, meterID domain.MeterID, month domain.Month) (domain.Reading, error) {
	id, err := uuid.Parse(string(meterID))
	if err != nil {
		return domain.Reading{}, domain.ErrInvalidMeterID
	}
	row, err := r.queries(ctx).GetReading(ctx, sqlcgen.GetReadingParams{MeterID: id, Month: string(month)})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Reading{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Reading{}, fmt.Errorf("get reading: %w", err)
	}
	return readingFrom(row.MeterID, row.Month, row.Value, row.ReadOn, row.PhotoObjectID), nil
}

func (r *Repository) UpsertReading(ctx context.Context, reading domain.Reading) error {
	id, err := uuid.Parse(string(reading.MeterID))
	if err != nil {
		return domain.ErrInvalidMeterID
	}
	readOn, err := time.Parse("2006-01-02", reading.ReadOn)
	if err != nil {
		return domain.ErrInvalidReadOn
	}
	if err := r.queries(ctx).UpsertReading(ctx, sqlcgen.UpsertReadingParams{
		MeterID: id, Month: string(reading.Month), Value: reading.Value, ReadOn: readOn,
		PhotoObjectID: optionalUUID(reading.PhotoObjectID),
	}); err != nil {
		return fmt.Errorf("upsert reading: %w", err)
	}
	return nil
}

func (r *Repository) UpsertUpload(ctx context.Context, reading domain.Reading) error {
	id, err := uuid.Parse(string(reading.MeterID))
	if err != nil {
		return domain.ErrInvalidMeterID
	}
	photo, err := uuid.Parse(string(reading.PhotoObjectID))
	if err != nil {
		return domain.ErrInvalidPhoto
	}
	readOn, err := time.Parse("2006-01-02", reading.ReadOn)
	if err != nil {
		return domain.ErrInvalidReadOn
	}
	if err := r.queries(ctx).UpsertUpload(ctx, sqlcgen.UpsertUploadParams{
		MeterID: id, Month: string(reading.Month), Value: reading.Value, ReadOn: readOn, PhotoObjectID: photo,
	}); err != nil {
		return fmt.Errorf("upsert upload: %w", err)
	}
	return nil
}

func (r *Repository) GetUploadByObject(ctx context.Context, objectID domain.ObjectID) (domain.Reading, error) {
	id, err := uuid.Parse(string(objectID))
	if err != nil {
		return domain.Reading{}, domain.ErrInvalidPhoto
	}
	row, err := r.queries(ctx).GetUploadByObject(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Reading{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Reading{}, fmt.Errorf("get upload: %w", err)
	}
	return domain.Reading{
		MeterID: domain.MeterID(row.MeterID.String()), Month: domain.Month(row.Month),
		Value: row.Value, ReadOn: row.ReadOn.Format("2006-01-02"),
		Status: domain.StatusAwaiting(), PhotoObjectID: domain.ObjectID(row.PhotoObjectID.String()),
	}, nil
}

func (r *Repository) DeleteUpload(ctx context.Context, meterID domain.MeterID, month domain.Month) error {
	id, err := uuid.Parse(string(meterID))
	if err != nil {
		return domain.ErrInvalidMeterID
	}
	if err := r.queries(ctx).DeleteUpload(ctx, sqlcgen.DeleteUploadParams{MeterID: id, Month: string(month)}); err != nil {
		return fmt.Errorf("delete upload: %w", err)
	}
	return nil
}

func (r *Repository) DeleteUploadByObject(ctx context.Context, objectID domain.ObjectID) error {
	id, err := uuid.Parse(string(objectID))
	if err != nil {
		return domain.ErrInvalidPhoto
	}
	if err := r.queries(ctx).DeleteUploadByObject(ctx, id); err != nil {
		return fmt.Errorf("delete upload: %w", err)
	}
	return nil
}

func parseMeterIDs(meterID domain.MeterID, apartmentID domain.ApartmentID) (uuid.UUID, uuid.UUID, error) {
	id, err := uuid.Parse(string(meterID))
	if err != nil {
		return uuid.Nil, uuid.Nil, domain.ErrInvalidMeterID
	}
	apt, err := uuid.Parse(string(apartmentID))
	if err != nil {
		return uuid.Nil, uuid.Nil, domain.ErrInvalidApartmentID
	}
	return id, apt, nil
}

func readingFrom(meterID uuid.UUID, month string, value float64, readOn time.Time, photo pgtype.UUID) domain.Reading {
	out := domain.Reading{
		MeterID: domain.MeterID(meterID.String()), Month: domain.Month(month),
		Value: value, ReadOn: readOn.Format("2006-01-02"), Status: domain.StatusCommitted(),
	}
	if photo.Valid {
		out.PhotoObjectID = domain.ObjectID(uuid.UUID(photo.Bytes).String())
	}
	return out
}

func optionalUUID(id domain.ObjectID) pgtype.UUID {
	if id == "" {
		return pgtype.UUID{}
	}
	parsed, err := uuid.Parse(string(id))
	if err != nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: parsed, Valid: true}
}
