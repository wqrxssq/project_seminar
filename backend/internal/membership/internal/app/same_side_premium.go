package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

// requireSameSidePremium allows a second person on a side when the inviter
// has Premium or a landlord/resident payer on this apartment has Premium.
// FR-19: the landlord's Premium opens shared access for both sides.
func requireSameSidePremium(
	ctx context.Context,
	store Store,
	premium Premium,
	apartmentID domain.ApartmentID,
	inviter domain.UserID,
) error {
	ok, err := premium.HasPremium(ctx, inviter)
	if err != nil {
		return fmt.Errorf("premium: %w", err)
	}
	if ok {
		return nil
	}
	members, err := store.ListByApartment(ctx, apartmentID)
	if err != nil {
		return fmt.Errorf("list members: %w", err)
	}
	for _, member := range members {
		if member.UserID == inviter {
			continue
		}
		if member.Role != domain.RoleLandlord && member.Role != domain.RoleResident {
			continue
		}
		ok, err := premium.HasPremium(ctx, member.UserID)
		if err != nil {
			return fmt.Errorf("premium: %w", err)
		}
		if ok {
			return nil
		}
	}
	return domain.ErrPremiumRequired
}
