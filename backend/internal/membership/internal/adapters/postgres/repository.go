// Package postgres implements app.Store on the membership database.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/adapters/postgres/sqlcgen"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
	platformpg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
)

var _ app.Store = (*Repository)(nil)

const (
	uniqueViolation = "23505"
	ownerIndex      = "memberships_one_owner_per_side"
	memberPK        = "memberships_pkey"
)

// Repository reads and writes sides and memberships.
type Repository struct {
	db sqlcgen.DBTX
}

func NewRepository(db sqlcgen.DBTX) *Repository {
	return &Repository{db: db}
}

func (r *Repository) queries(ctx context.Context) *sqlcgen.Queries {
	return sqlcgen.New(platformpg.DB(ctx, r.db))
}

func (r *Repository) LockUser(ctx context.Context, userID domain.UserID) error {
	uid, err := uuid.Parse(string(userID))
	if err != nil {
		return domain.ErrInvalidUserID
	}
	q := r.queries(ctx)
	if err := q.UpsertUserSlot(ctx, uid); err != nil {
		return fmt.Errorf("upsert user slot: %w", err)
	}
	if _, err := q.LockUserSlot(ctx, uid); err != nil {
		return fmt.Errorf("lock user slot: %w", err)
	}
	return nil
}

func (r *Repository) GetMembership(ctx context.Context, apartmentID domain.ApartmentID, userID domain.UserID) (domain.Membership, error) {
	apt, uid, err := parseIDs(apartmentID, userID)
	if err != nil {
		return domain.Membership{}, err
	}
	row, err := r.queries(ctx).GetMembership(ctx, sqlcgen.GetMembershipParams{ApartmentID: apt, UserID: uid})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Membership{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Membership{}, fmt.Errorf("get membership: %w", err)
	}
	return membershipFromRow(row.ApartmentID, row.UserID, row.Side, row.Role, row.IsOwner), nil
}

func (r *Repository) CountByUser(ctx context.Context, userID domain.UserID) (int, error) {
	uid, err := uuid.Parse(string(userID))
	if err != nil {
		return 0, domain.ErrInvalidUserID
	}
	n, err := r.queries(ctx).CountUserApartments(ctx, uid)
	if err != nil {
		return 0, fmt.Errorf("count apartments: %w", err)
	}
	return int(n), nil
}

func (r *Repository) InsertSide(ctx context.Context, apartmentID domain.ApartmentID, side domain.Side) error {
	apt, err := uuid.Parse(string(apartmentID))
	if err != nil {
		return domain.ErrInvalidApartmentID
	}
	if err := r.queries(ctx).InsertSide(ctx, sqlcgen.InsertSideParams{ApartmentID: apt, Side: string(side)}); err != nil {
		return fmt.Errorf("insert side: %w", err)
	}
	return nil
}

func (r *Repository) InsertOwner(ctx context.Context, m domain.Membership) error {
	apt, uid, err := parseIDs(m.ApartmentID, m.UserID)
	if err != nil {
		return err
	}
	err = r.queries(ctx).InsertMembership(ctx, sqlcgen.InsertMembershipParams{
		ApartmentID: apt,
		UserID:      uid,
		Side:        string(m.Side),
		Role:        string(m.Role),
		IsOwner:     m.Owner,
	})
	if err != nil {
		return mapInsertErr(err)
	}
	return nil
}

func (r *Repository) ListByUser(ctx context.Context, userID domain.UserID) ([]domain.Membership, error) {
	uid, err := uuid.Parse(string(userID))
	if err != nil {
		return nil, domain.ErrInvalidUserID
	}
	rows, err := r.queries(ctx).ListMembershipsByUser(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("list user memberships: %w", err)
	}
	out := make([]domain.Membership, 0, len(rows))
	for _, row := range rows {
		out = append(out, membershipFromRow(row.ApartmentID, row.UserID, row.Side, row.Role, row.IsOwner))
	}
	return out, nil
}

func (r *Repository) ListByApartment(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Membership, error) {
	apt, err := uuid.Parse(string(apartmentID))
	if err != nil {
		return nil, domain.ErrInvalidApartmentID
	}
	rows, err := r.queries(ctx).ListMembershipsByApartment(ctx, apt)
	if err != nil {
		return nil, fmt.Errorf("list apartment members: %w", err)
	}
	out := make([]domain.Membership, 0, len(rows))
	for _, row := range rows {
		out = append(out, membershipFromRow(row.ApartmentID, row.UserID, row.Side, row.Role, row.IsOwner))
	}
	return out, nil
}

func parseIDs(apartmentID domain.ApartmentID, userID domain.UserID) (uuid.UUID, uuid.UUID, error) {
	apt, err := uuid.Parse(string(apartmentID))
	if err != nil {
		return uuid.UUID{}, uuid.UUID{}, domain.ErrInvalidApartmentID
	}
	uid, err := uuid.Parse(string(userID))
	if err != nil {
		return uuid.UUID{}, uuid.UUID{}, domain.ErrInvalidUserID
	}
	return apt, uid, nil
}

func membershipFromRow(apartmentID, userID uuid.UUID, side, role string, owner bool) domain.Membership {
	return domain.Membership{
		ApartmentID: domain.ApartmentID(apartmentID.String()),
		UserID:      domain.UserID(userID.String()),
		Side:        domain.Side(side),
		Role:        domain.Role(role),
		Owner:       owner,
	}
}

func mapInsertErr(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		switch pgErr.ConstraintName {
		case ownerIndex:
			return domain.ErrSideHasOwner
		case memberPK:
			return domain.ErrAlreadyMember
		}
	}
	return fmt.Errorf("insert membership: %w", err)
}
