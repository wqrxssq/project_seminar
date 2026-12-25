package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/adapters/postgres/sqlcgen"
	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/domain"
	platformpg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
)

var _ app.Store = (*Repository)(nil)

// Repository reads and writes archive metadata.
type Repository struct {
	db sqlcgen.DBTX
}

func NewRepository(db sqlcgen.DBTX) *Repository {
	return &Repository{db: db}
}

func (r *Repository) queries(ctx context.Context) *sqlcgen.Queries {
	return sqlcgen.New(platformpg.DB(ctx, r.db))
}

func (r *Repository) Insert(ctx context.Context, doc domain.Document) error {
	params, err := insertParams(doc)
	if err != nil {
		return err
	}
	if err := r.queries(ctx).InsertDocument(ctx, params); err != nil {
		return fmt.Errorf("insert document: %w", err)
	}
	return nil
}

func (r *Repository) Get(ctx context.Context, apartmentID domain.ApartmentID, id domain.DocumentID) (domain.Document, error) {
	apt, docID, err := parseDocKeys(apartmentID, id)
	if err != nil {
		return domain.Document{}, err
	}
	row, err := r.queries(ctx).GetDocument(ctx, sqlcgen.GetDocumentParams{ApartmentID: apt, ID: docID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Document{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Document{}, fmt.Errorf("get document: %w", err)
	}
	return documentFrom(row.ID, row.ApartmentID, row.Title, row.Type, row.Visibility, row.ExpiresOn, row.AuthorUserID, row.AuthorRole, row.TenantGeneration, row.ObjectID, row.Status, row.Deleted), nil
}

func (r *Repository) GetByObject(ctx context.Context, objectID domain.ObjectID) (domain.Document, error) {
	obj, err := uuid.Parse(string(objectID))
	if err != nil {
		return domain.Document{}, domain.ErrInvalidFile
	}
	row, err := r.queries(ctx).GetDocumentByObject(ctx, obj)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Document{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Document{}, fmt.Errorf("get document by object: %w", err)
	}
	return documentFrom(row.ID, row.ApartmentID, row.Title, row.Type, row.Visibility, row.ExpiresOn, row.AuthorUserID, row.AuthorRole, row.TenantGeneration, row.ObjectID, row.Status, row.Deleted), nil
}

func (r *Repository) ListAvailable(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Document, error) {
	apt, err := uuid.Parse(string(apartmentID))
	if err != nil {
		return nil, domain.ErrInvalidApartmentID
	}
	rows, err := r.queries(ctx).ListDocuments(ctx, apt)
	if err != nil {
		return nil, fmt.Errorf("list documents: %w", err)
	}
	out := make([]domain.Document, 0, len(rows))
	for i := range rows {
		row := rows[i]
		out = append(out, documentFrom(row.ID, row.ApartmentID, row.Title, row.Type, row.Visibility, row.ExpiresOn, row.AuthorUserID, row.AuthorRole, row.TenantGeneration, row.ObjectID, row.Status, row.Deleted))
	}
	return out, nil
}

func (r *Repository) MarkAvailable(ctx context.Context, objectID domain.ObjectID) error {
	obj, err := uuid.Parse(string(objectID))
	if err != nil {
		return domain.ErrInvalidFile
	}
	if _, err := r.queries(ctx).MarkAvailable(ctx, obj); err != nil {
		return fmt.Errorf("mark document available: %w", err)
	}
	return nil
}

func (r *Repository) DeleteByObject(ctx context.Context, objectID domain.ObjectID) error {
	obj, err := uuid.Parse(string(objectID))
	if err != nil {
		return domain.ErrInvalidFile
	}
	if err := r.queries(ctx).DeleteByObject(ctx, obj); err != nil {
		return fmt.Errorf("drop rejected document: %w", err)
	}
	return nil
}

func (r *Repository) MarkDeleted(ctx context.Context, apartmentID domain.ApartmentID, id domain.DocumentID) error {
	apt, docID, err := parseDocKeys(apartmentID, id)
	if err != nil {
		return err
	}
	if _, err := r.queries(ctx).MarkDeleted(ctx, sqlcgen.MarkDeletedParams{ApartmentID: apt, ID: docID}); err != nil {
		return fmt.Errorf("mark document deleted: %w", err)
	}
	return nil
}

func insertParams(doc domain.Document) (sqlcgen.InsertDocumentParams, error) {
	id, err := uuid.Parse(string(doc.ID))
	if err != nil {
		return sqlcgen.InsertDocumentParams{}, domain.ErrInvalidDocumentID
	}
	apt, err := uuid.Parse(string(doc.ApartmentID))
	if err != nil {
		return sqlcgen.InsertDocumentParams{}, domain.ErrInvalidApartmentID
	}
	author, err := uuid.Parse(string(doc.AuthorUserID))
	if err != nil {
		return sqlcgen.InsertDocumentParams{}, domain.ErrInvalidUserID
	}
	obj, err := uuid.Parse(string(doc.ObjectID))
	if err != nil {
		return sqlcgen.InsertDocumentParams{}, domain.ErrInvalidFile
	}
	var expires pgtype.Date
	if doc.ExpiresOn != "" {
		day, parseErr := time.Parse("2006-01-02", string(doc.ExpiresOn))
		if parseErr != nil {
			return sqlcgen.InsertDocumentParams{}, domain.ErrInvalidDate
		}
		expires = pgtype.Date{Time: day, Valid: true}
	}
	return sqlcgen.InsertDocumentParams{
		ID: id, ApartmentID: apt, Title: doc.Title, Type: string(doc.Type), Visibility: string(doc.Visibility),
		ExpiresOn: expires, AuthorUserID: author, AuthorRole: string(doc.AuthorRole),
		TenantGeneration: int32(max(doc.TenantGeneration, 1)), ObjectID: obj, Status: string(doc.Status), //nolint:gosec // generation is a small occupancy counter
	}, nil
}

func parseDocKeys(apartmentID domain.ApartmentID, id domain.DocumentID) (uuid.UUID, uuid.UUID, error) {
	apt, err := uuid.Parse(string(apartmentID))
	if err != nil {
		return uuid.UUID{}, uuid.UUID{}, domain.ErrInvalidApartmentID
	}
	docID, err := uuid.Parse(string(id))
	if err != nil {
		return uuid.UUID{}, uuid.UUID{}, domain.ErrInvalidDocumentID
	}
	return apt, docID, nil
}

func documentFrom(
	id, apartmentID uuid.UUID,
	title, typ, visibility string,
	expires pgtype.Date,
	author uuid.UUID,
	role string,
	generation int32,
	objectID uuid.UUID,
	status string,
	deleted bool,
) domain.Document {
	doc := domain.Document{
		ID: domain.DocumentID(id.String()), ApartmentID: domain.ApartmentID(apartmentID.String()),
		Title: title, Type: domain.Type(typ), Visibility: domain.Visibility(visibility),
		AuthorUserID: domain.UserID(author.String()), AuthorRole: domain.Role(role),
		TenantGeneration: int(generation), ObjectID: domain.ObjectID(objectID.String()),
		Status: domain.Status(status), Deleted: deleted,
	}
	if expires.Valid {
		doc.ExpiresOn = domain.Date(expires.Time.Format("2006-01-02"))
	}
	return doc
}
