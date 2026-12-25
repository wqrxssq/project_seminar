// Package postgres implements app.Store on the passport database.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/adapters/postgres/sqlcgen"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
	platformpg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
)

var _ app.Store = (*Repository)(nil)

// Repository reads and writes apartments. Owner is not stored here.
type Repository struct {
	db sqlcgen.DBTX
}

func NewRepository(db sqlcgen.DBTX) *Repository {
	return &Repository{db: db}
}

func (r *Repository) queries(ctx context.Context) *sqlcgen.Queries {
	return sqlcgen.New(platformpg.DB(ctx, r.db))
}

func (r *Repository) Insert(ctx context.Context, apt domain.Apartment) error {
	id, err := uuid.Parse(string(apt.ID))
	if err != nil {
		return domain.ErrInvalidApartmentID
	}
	if err := r.queries(ctx).InsertApartment(ctx, sqlcgen.InsertApartmentParams{
		ID:     id,
		Status: string(apt.Status),
	}); err != nil {
		return fmt.Errorf("insert apartment: %w", err)
	}
	return nil
}

func (r *Repository) Get(ctx context.Context, id domain.ApartmentID) (domain.Apartment, error) {
	uid, err := uuid.Parse(string(id))
	if err != nil {
		return domain.Apartment{}, app.ErrNotFound
	}
	row, err := r.queries(ctx).GetApartment(ctx, uid)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Apartment{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Apartment{}, fmt.Errorf("get apartment: %w", err)
	}
	return apartmentFromRow(row.ID, row.Status)
}

func (r *Repository) Activate(ctx context.Context, id domain.ApartmentID) error {
	uid, err := uuid.Parse(string(id))
	if err != nil {
		return domain.ErrInvalidApartmentID
	}
	n, err := r.queries(ctx).ActivateApartment(ctx, uid)
	if err != nil {
		return fmt.Errorf("activate apartment: %w", err)
	}
	if n == 0 {
		return app.ErrNotFound
	}
	return nil
}

func (r *Repository) DeleteProvisioning(ctx context.Context, id domain.ApartmentID) error {
	uid, err := uuid.Parse(string(id))
	if err != nil {
		return domain.ErrInvalidApartmentID
	}
	if err := r.queries(ctx).DeleteProvisioningApartment(ctx, uid); err != nil {
		return fmt.Errorf("delete provisioning apartment: %w", err)
	}
	return nil
}

func (r *Repository) ListActiveByIDs(ctx context.Context, ids []domain.ApartmentID) ([]domain.Apartment, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	uids := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		uid, err := uuid.Parse(string(id))
		if err != nil {
			return nil, domain.ErrInvalidApartmentID
		}
		uids = append(uids, uid)
	}
	rows, err := r.queries(ctx).ListActiveApartmentsByIDs(ctx, uids)
	if err != nil {
		return nil, fmt.Errorf("list apartments: %w", err)
	}
	out := make([]domain.Apartment, 0, len(rows))
	for _, row := range rows {
		apt, err := apartmentFromRow(row.ID, row.Status)
		if err != nil {
			return nil, err
		}
		out = append(out, apt)
	}
	return out, nil
}

func (r *Repository) ListActiveIDs(ctx context.Context) ([]domain.ApartmentID, error) {
	rows, err := r.queries(ctx).ListActiveApartmentIDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("list active apartment ids: %w", err)
	}
	out := make([]domain.ApartmentID, 0, len(rows))
	for _, id := range rows {
		out = append(out, domain.ApartmentID(id.String()))
	}
	return out, nil
}

func apartmentFromRow(id uuid.UUID, status string) (domain.Apartment, error) {
	st, err := domain.ParseStatus(status)
	if err != nil {
		return domain.Apartment{}, err
	}
	return domain.Apartment{ID: domain.ApartmentID(id.String()), Status: st}, nil
}

func (r *Repository) InsertRoom(ctx context.Context, room domain.Room) error {
	id, apartmentID, err := parseRoomKeys(room.ID, room.ApartmentID)
	if err != nil {
		return err
	}
	if err := r.queries(ctx).InsertRoom(ctx, sqlcgen.InsertRoomParams{
		ID:          id,
		ApartmentID: apartmentID,
		Name:        room.Name,
	}); err != nil {
		return fmt.Errorf("insert room: %w", err)
	}
	return nil
}

func (r *Repository) GetRoom(ctx context.Context, apartmentID domain.ApartmentID, roomID domain.RoomID) (domain.Room, error) {
	id, aptID, err := parseRoomKeys(roomID, apartmentID)
	if err != nil {
		return domain.Room{}, app.ErrNotFound
	}
	row, err := r.queries(ctx).GetRoom(ctx, sqlcgen.GetRoomParams{ApartmentID: aptID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Room{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Room{}, fmt.Errorf("get room: %w", err)
	}
	return roomFromRow(row.ID, row.ApartmentID, row.Name), nil
}

func (r *Repository) UpdateRoom(ctx context.Context, room domain.Room) error {
	id, apartmentID, err := parseRoomKeys(room.ID, room.ApartmentID)
	if err != nil {
		return err
	}
	n, err := r.queries(ctx).UpdateRoom(ctx, sqlcgen.UpdateRoomParams{
		ApartmentID: apartmentID,
		ID:          id,
		Name:        room.Name,
	})
	if err != nil {
		return fmt.Errorf("update room: %w", err)
	}
	if n == 0 {
		return app.ErrNotFound
	}
	return nil
}

func (r *Repository) ListRooms(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Room, error) {
	aptID, err := uuid.Parse(string(apartmentID))
	if err != nil {
		return nil, domain.ErrInvalidApartmentID
	}
	rows, err := r.queries(ctx).ListRooms(ctx, aptID)
	if err != nil {
		return nil, fmt.Errorf("list rooms: %w", err)
	}
	out := make([]domain.Room, 0, len(rows))
	for _, row := range rows {
		out = append(out, roomFromRow(row.ID, row.ApartmentID, row.Name))
	}
	return out, nil
}

func (r *Repository) ListRoomsByApartmentIDs(ctx context.Context, ids []domain.ApartmentID) ([]domain.Room, error) {
	uids, err := parseApartmentIDs(ids)
	if err != nil {
		return nil, err
	}
	if len(uids) == 0 {
		return nil, nil
	}
	rows, err := r.queries(ctx).ListRoomsByApartmentIDs(ctx, uids)
	if err != nil {
		return nil, fmt.Errorf("list rooms: %w", err)
	}
	out := make([]domain.Room, 0, len(rows))
	for _, row := range rows {
		out = append(out, roomFromRow(row.ID, row.ApartmentID, row.Name))
	}
	return out, nil
}

func (r *Repository) InsertAppliance(ctx context.Context, appliance domain.Appliance) error {
	id, apartmentID, roomID, err := parseApplianceKeys(appliance)
	if err != nil {
		return err
	}
	if err := r.queries(ctx).InsertAppliance(ctx, sqlcgen.InsertApplianceParams{
		ID:          id,
		ApartmentID: apartmentID,
		RoomID:      roomID,
		Name:        appliance.Name,
	}); err != nil {
		return fmt.Errorf("insert appliance: %w", err)
	}
	return nil
}

func (r *Repository) GetAppliance(ctx context.Context, apartmentID domain.ApartmentID, applianceID domain.ApplianceID) (domain.Appliance, error) {
	aptID, err := uuid.Parse(string(apartmentID))
	if err != nil {
		return domain.Appliance{}, app.ErrNotFound
	}
	id, err := uuid.Parse(string(applianceID))
	if err != nil {
		return domain.Appliance{}, app.ErrNotFound
	}
	row, err := r.queries(ctx).GetAppliance(ctx, sqlcgen.GetApplianceParams{ApartmentID: aptID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Appliance{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Appliance{}, fmt.Errorf("get appliance: %w", err)
	}
	return applianceFromRow(row.ID, row.ApartmentID, row.RoomID, row.Name), nil
}

func (r *Repository) UpdateAppliance(ctx context.Context, appliance domain.Appliance) error {
	id, apartmentID, roomID, err := parseApplianceKeys(appliance)
	if err != nil {
		return err
	}
	n, err := r.queries(ctx).UpdateAppliance(ctx, sqlcgen.UpdateApplianceParams{
		ApartmentID: apartmentID,
		ID:          id,
		Name:        appliance.Name,
		RoomID:      roomID,
	})
	if err != nil {
		return fmt.Errorf("update appliance: %w", err)
	}
	if n == 0 {
		return app.ErrNotFound
	}
	return nil
}

func (r *Repository) ListAppliances(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Appliance, error) {
	aptID, err := uuid.Parse(string(apartmentID))
	if err != nil {
		return nil, domain.ErrInvalidApartmentID
	}
	rows, err := r.queries(ctx).ListAppliances(ctx, aptID)
	if err != nil {
		return nil, fmt.Errorf("list appliances: %w", err)
	}
	out := make([]domain.Appliance, 0, len(rows))
	for _, row := range rows {
		out = append(out, applianceFromRow(row.ID, row.ApartmentID, row.RoomID, row.Name))
	}
	return out, nil
}

func (r *Repository) ListAppliancesByApartmentIDs(ctx context.Context, ids []domain.ApartmentID) ([]domain.Appliance, error) {
	uids, err := parseApartmentIDs(ids)
	if err != nil {
		return nil, err
	}
	if len(uids) == 0 {
		return nil, nil
	}
	rows, err := r.queries(ctx).ListAppliancesByApartmentIDs(ctx, uids)
	if err != nil {
		return nil, fmt.Errorf("list appliances: %w", err)
	}
	out := make([]domain.Appliance, 0, len(rows))
	for _, row := range rows {
		out = append(out, applianceFromRow(row.ID, row.ApartmentID, row.RoomID, row.Name))
	}
	return out, nil
}

func parseApartmentIDs(ids []domain.ApartmentID) ([]uuid.UUID, error) {
	uids := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		uid, err := uuid.Parse(string(id))
		if err != nil {
			return nil, domain.ErrInvalidApartmentID
		}
		uids = append(uids, uid)
	}
	return uids, nil
}

func parseRoomKeys(roomID domain.RoomID, apartmentID domain.ApartmentID) (uuid.UUID, uuid.UUID, error) {
	id, err := uuid.Parse(string(roomID))
	if err != nil {
		return uuid.UUID{}, uuid.UUID{}, domain.ErrInvalidRoomID
	}
	aptID, err := uuid.Parse(string(apartmentID))
	if err != nil {
		return uuid.UUID{}, uuid.UUID{}, domain.ErrInvalidApartmentID
	}
	return id, aptID, nil
}

func parseApplianceKeys(appliance domain.Appliance) (uuid.UUID, uuid.UUID, pgtype.UUID, error) {
	id, err := uuid.Parse(string(appliance.ID))
	if err != nil {
		return uuid.UUID{}, uuid.UUID{}, pgtype.UUID{}, domain.ErrInvalidApplianceID
	}
	aptID, err := uuid.Parse(string(appliance.ApartmentID))
	if err != nil {
		return uuid.UUID{}, uuid.UUID{}, pgtype.UUID{}, domain.ErrInvalidApartmentID
	}
	var roomID pgtype.UUID
	if appliance.RoomID != nil {
		parsed, err := uuid.Parse(string(*appliance.RoomID))
		if err != nil {
			return uuid.UUID{}, uuid.UUID{}, pgtype.UUID{}, domain.ErrInvalidRoomID
		}
		roomID = pgtype.UUID{Bytes: parsed, Valid: true}
	}
	return id, aptID, roomID, nil
}

func roomFromRow(id, apartmentID uuid.UUID, name string) domain.Room {
	return domain.Room{
		ID:          domain.RoomID(id.String()),
		ApartmentID: domain.ApartmentID(apartmentID.String()),
		Name:        name,
	}
}

func applianceFromRow(id, apartmentID uuid.UUID, roomID pgtype.UUID, name string) domain.Appliance {
	appliance := domain.Appliance{
		ID:          domain.ApplianceID(id.String()),
		ApartmentID: domain.ApartmentID(apartmentID.String()),
		Name:        name,
	}
	if roomID.Valid {
		rid := domain.RoomID(uuid.UUID(roomID.Bytes).String())
		appliance.RoomID = &rid
	}
	return appliance
}
