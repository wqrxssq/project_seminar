package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
)

// SubmitPurchase verifies a store receipt and grants Premium on success.
type SubmitPurchase struct {
	store      Store
	tx         TxManager
	verifier   StoreVerifier
	membership Membership
}

func NewSubmitPurchase(store Store, tx TxManager, verifier StoreVerifier, membership Membership) *SubmitPurchase {
	return &SubmitPurchase{store: store, tx: tx, verifier: verifier, membership: membership}
}

func (uc *SubmitPurchase) Handle(ctx context.Context, rawUserID, rawStore, rawReceipt string) (domain.Entitlement, error) {
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return domain.Entitlement{}, err
	}
	store, err := domain.ParseStore(rawStore)
	if err != nil {
		return domain.Entitlement{}, err
	}
	receipt, err := domain.ParseReceipt(rawReceipt)
	if err != nil {
		return domain.Entitlement{}, err
	}

	if err := uc.refuseTenantWithLandlord(ctx, userID); err != nil {
		return domain.Entitlement{}, err
	}

	accepted, err := uc.verifier.Verify(ctx, store, receipt)
	if err != nil {
		return domain.Entitlement{}, fmt.Errorf("verify receipt: %w", err)
	}
	if !accepted {
		return loadEntitlement(ctx, uc.store, userID)
	}

	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		return uc.store.GrantPremium(ctx, userID, store, receipt)
	})
	if err != nil {
		return domain.Entitlement{}, err
	}
	return domain.Premium(), nil
}

func (uc *SubmitPurchase) refuseTenantWithLandlord(ctx context.Context, userID domain.UserID) error {
	occupancy, err := uc.membership.ListUserApartments(ctx, userID)
	if err != nil {
		return fmt.Errorf("list apartments: %w", err)
	}
	membersByApartment := make(map[domain.ApartmentID][]domain.Member, len(occupancy))
	for _, row := range occupancy {
		if row.Role != domain.RoleTenant {
			continue
		}
		members, err := uc.membership.ListMembers(ctx, row.ApartmentID)
		if err != nil {
			return fmt.Errorf("list members: %w", err)
		}
		membersByApartment[row.ApartmentID] = members
	}
	return domain.CanPurchase(occupancy, membersByApartment)
}
