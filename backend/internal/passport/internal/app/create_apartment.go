package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

const compensateTimeout = 2 * time.Second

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

	recovered, ok, err := uc.recoverPending(ctx, userID, role)
	if err != nil {
		return domain.View{}, err
	}
	if ok {
		return recovered, nil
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

	if err := uc.claimOrCompensate(ctx, apt.ID, userID, role, limit); err != nil {
		return domain.View{}, err
	}

	active, err := finishActive(ctx, uc.store, apt)
	if err != nil {
		return domain.View{}, err
	}

	members, err := uc.membership.ListMembers(ctx, active.ID)
	if err != nil {
		return domain.View{}, fmt.Errorf("list members: %w", err)
	}
	rooms, appliances, err := loadInventory(ctx, uc.store, active.ID)
	if err != nil {
		return domain.View{}, err
	}
	return domain.View{Apartment: active, Role: role, Members: members, Rooms: rooms, Appliances: appliances}, nil
}

func (uc *CreateApartment) claimOrCompensate(ctx context.Context, apartmentID domain.ApartmentID, userID domain.UserID, role domain.Role, limit int) error {
	claimErr := uc.membership.ClaimOwner(ctx, apartmentID, userID, role, limit)
	if claimErr == nil {
		return nil
	}

	claimed, probeErr := uc.claimed(ctx, apartmentID, userID)
	switch {
	case probeErr == nil && claimed:
		return nil
	case probeErr == nil && !claimed:
		return uc.failClaim(ctx, apartmentID, claimErr)
	case uncertainClaim(claimErr):
		// The claim may have landed; keep the row so Get/List/Create can finish Activate.
		return claimErr
	default:
		return uc.failClaim(ctx, apartmentID, claimErr)
	}
}

func (uc *CreateApartment) claimed(ctx context.Context, apartmentID domain.ApartmentID, userID domain.UserID) (bool, error) {
	_, err := uc.membership.Authorize(ctx, apartmentID, userID)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, domain.ErrNotMember) {
		return false, nil
	}
	return false, err
}

func uncertainClaim(err error) bool {
	return errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)
}

func (uc *CreateApartment) failClaim(ctx context.Context, apartmentID domain.ApartmentID, claimErr error) error {
	if err := uc.dropProvisioning(ctx, apartmentID); err != nil {
		return errors.Join(claimErr, err)
	}
	return claimErr
}

func (uc *CreateApartment) dropProvisioning(ctx context.Context, apartmentID domain.ApartmentID) error {
	cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), compensateTimeout)
	defer cancel()
	if err := uc.tx.WithinTx(cctx, func(ctx context.Context) error {
		return uc.store.DeleteProvisioning(ctx, apartmentID)
	}); err != nil {
		return fmt.Errorf("drop provisioning apartment: %w", err)
	}
	return nil
}

func (uc *CreateApartment) recoverPending(ctx context.Context, userID domain.UserID, role domain.Role) (domain.View, bool, error) {
	links, err := uc.membership.ListUserApartments(ctx, userID)
	if err != nil {
		return domain.View{}, false, fmt.Errorf("list memberships: %w", err)
	}
	var recovered *domain.View
	for _, link := range links {
		apt, err := uc.store.Get(ctx, link.ApartmentID)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return domain.View{}, false, fmt.Errorf("load apartment: %w", err)
		}
		if apt.Status != domain.StatusProvisioning {
			continue
		}
		active, err := finishActive(ctx, uc.store, apt)
		if err != nil {
			return domain.View{}, false, err
		}
		if recovered != nil || link.Role != role {
			continue
		}
		members, err := uc.membership.ListMembers(ctx, active.ID)
		if err != nil {
			return domain.View{}, false, fmt.Errorf("list members: %w", err)
		}
		rooms, appliances, err := loadInventory(ctx, uc.store, active.ID)
		if err != nil {
			return domain.View{}, false, err
		}
		view := domain.View{Apartment: active, Role: link.Role, Members: members, Rooms: rooms, Appliances: appliances}
		recovered = &view
	}
	if recovered != nil {
		return *recovered, true, nil
	}
	return domain.View{}, false, nil
}
