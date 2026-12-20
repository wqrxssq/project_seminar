package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

// CreateApartment issues an id, claims the owner, and activates the passport.
type CreateApartment struct {
	store      Store
	membership Membership
	billing    Entitlements
	ids        IDGenerator
	tx         TxManager
}

func NewCreateApartment(store Store, membership Membership, billing Entitlements, ids IDGenerator, tx TxManager) *CreateApartment {
	return &CreateApartment{store: store, membership: membership, billing: billing, ids: ids, tx: tx}
}

func (uc *CreateApartment) Handle(ctx context.Context, rawUserID, rawRole string) (domain.View, error) {
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return domain.View{}, err
	}
	role, err := domain.ParseRole(rawRole)
	if err != nil {
		return domain.View{}, err
	}
	limit, err := uc.billing.ApartmentLimit(ctx, userID)
	if err != nil {
		return domain.View{}, fmt.Errorf("apartment limit: %w", err)
	}

	id := uc.ids.NewApartmentID()
	apt, err := domain.NewApartment(id)
	if err != nil {
		return domain.View{}, err
	}
	if err := uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		return uc.store.Insert(ctx, apt)
	}); err != nil {
		return domain.View{}, fmt.Errorf("insert apartment: %w", err)
	}

	if err := uc.membership.ClaimOwner(ctx, apt.ID, userID, role, limit); err != nil {
		_ = uc.store.DeleteProvisioning(ctx, apt.ID)
		return domain.View{}, err
	}

	if err := uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		return uc.store.Activate(ctx, apt.ID)
	}); err != nil {
		return domain.View{}, fmt.Errorf("activate apartment: %w", err)
	}
	active, err := apt.Activate()
	if err != nil {
		return domain.View{}, err
	}

	members, err := uc.membership.ListMembers(ctx, active.ID)
	if err != nil {
		return domain.View{}, fmt.Errorf("list members: %w", err)
	}
	return domain.View{Apartment: active, Role: role, Members: members}, nil
}
