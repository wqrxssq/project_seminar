package domain

import (
	"fmt"
	"time"
)

// MonthlyPriceRUB is the single Premium price shown to the client.
// The product range is 199–499 inclusive; this draft picks 299.
const MonthlyPriceRUB = 299

// Plan is the caller's tariff.
type Plan string

const (
	PlanBase    Plan = "base"
	PlanPremium Plan = "premium"
)

// Store is the in-app purchase channel.
type Store string

const (
	StoreAppStore   Store = "app_store"
	StoreGooglePlay Store = "google_play"
)

// Entitlement is the caller's current tariff and apartment cap.
type Entitlement struct {
	Plan            Plan
	ApartmentLimit  int
	MonthlyPriceRUB int
	ExpiresAt       time.Time
}

// Record is the stored plan row. Premium without a future expiry is inactive.
type Record struct {
	Plan      Plan
	ExpiresAt time.Time
}

// NotifyAction is what a store event does to the stored entitlement.
type NotifyAction string

const (
	NotifyRenew  NotifyAction = "renew"
	NotifyRevoke NotifyAction = "revoke"
	NotifyIgnore NotifyAction = "ignore"
)

// Notification is a parsed store event keyed by the original purchase receipt.
type Notification struct {
	ID      string
	Receipt string
	Action  NotifyAction
}

// Base is the default entitlement for a user who has not purchased Premium.
func Base() Entitlement {
	return Entitlement{Plan: PlanBase, ApartmentLimit: 1, MonthlyPriceRUB: MonthlyPriceRUB}
}

// Premium is the entitlement after a successful unique store receipt.
func Premium() Entitlement {
	return PremiumUntil(time.Time{})
}

// PremiumUntil is Premium that lasts until expiresAt. A zero time means the
// caller has not attached a clock yet.
func PremiumUntil(expiresAt time.Time) Entitlement {
	return Entitlement{
		Plan:            PlanPremium,
		ApartmentLimit:  5,
		MonthlyPriceRUB: MonthlyPriceRUB,
		ExpiresAt:       expiresAt,
	}
}

// NextExpiry is one calendar month after from. Premium is sold monthly (FR-19).
// The day is clamped so 31 January ends on the last day of February.
func NextExpiry(from time.Time) time.Time {
	t := from.UTC()
	year, month, day := t.Date()
	firstOfNext := time.Date(year, month+1, 1, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
	lastDay := firstOfNext.AddDate(0, 1, -1).Day()
	if day > lastDay {
		day = lastDay
	}
	return time.Date(firstOfNext.Year(), firstOfNext.Month(), day, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
}

// RenewFrom extends from the later of now and the current expiry.
func RenewFrom(now, current time.Time) time.Time {
	start := now.UTC()
	if current.After(start) {
		start = current.UTC()
	}
	return NextExpiry(start)
}

// Active reports whether stored Premium still grants access at now.
func (r Record) Active(now time.Time) bool {
	return r.Plan == PlanPremium && r.ExpiresAt.After(now)
}

// Effective maps a stored row onto the product caps at now.
func (r Record) Effective(now time.Time) Entitlement {
	if r.Active(now) {
		return PremiumUntil(r.ExpiresAt)
	}
	return Base()
}

// ParsePlan accepts base or premium.
func ParsePlan(raw string) (Plan, error) {
	switch Plan(raw) {
	case PlanBase, PlanPremium:
		return Plan(raw), nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidPlan, raw)
	}
}

// EntitlementFor maps a stored plan onto the product caps.
// Callers that know expiry should use Record.Effective instead.
func EntitlementFor(plan Plan) (Entitlement, error) {
	switch plan {
	case PlanBase:
		return Base(), nil
	case PlanPremium:
		return Premium(), nil
	default:
		return Entitlement{}, fmt.Errorf("%w: %q", ErrInvalidPlan, plan)
	}
}

// ParseNotifyAction accepts renew, revoke, or ignore.
func ParseNotifyAction(raw string) (NotifyAction, error) {
	switch NotifyAction(raw) {
	case NotifyRenew, NotifyRevoke, NotifyIgnore:
		return NotifyAction(raw), nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidNotification, raw)
	}
}

// ParseStore accepts app_store or google_play.
func ParseStore(raw string) (Store, error) {
	switch Store(raw) {
	case StoreAppStore, StoreGooglePlay:
		return Store(raw), nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidStore, raw)
	}
}

// ParseReceipt rejects an empty store payload. The bytes stay opaque.
func ParseReceipt(raw string) (string, error) {
	if raw == "" {
		return "", ErrInvalidReceipt
	}
	return raw, nil
}

// Role is the caller's place in an apartment, as reported by membership.
type Role string

const (
	RoleLandlord Role = "landlord"
	RoleTenant   Role = "tenant"
	RoleResident Role = "resident"
)

// ParseRole accepts landlord, tenant, or resident.
func ParseRole(raw string) (Role, error) {
	switch Role(raw) {
	case RoleLandlord, RoleTenant, RoleResident:
		return Role(raw), nil
	default:
		return "", fmt.Errorf("invalid role: %q", raw)
	}
}

// Occupancy is one apartment membership used to decide who may pay.
type Occupancy struct {
	ApartmentID ApartmentID
	Role        Role
}

// Member is one person on an apartment, as reported by membership.
type Member struct {
	Role Role
}

// LandlordPresent reports whether the landlord side is occupied.
// A resident sits on that side until a tenant invite converts them.
func LandlordPresent(members []Member) bool {
	for _, member := range members {
		if member.Role == RoleLandlord || member.Role == RoleResident {
			return true
		}
	}
	return false
}

// CanPurchase applies NFR-8 without an apartment field on the public contract.
// A landlord or resident may pay. A tenant may pay only when no apartment of
// theirs currently has a landlord. A user with no apartments may pay.
func CanPurchase(occupancy []Occupancy, membersByApartment map[ApartmentID][]Member) error {
	payer := false
	tenantApts := make([]ApartmentID, 0, len(occupancy))
	for _, row := range occupancy {
		switch row.Role {
		case RoleLandlord, RoleResident:
			payer = true
		case RoleTenant:
			tenantApts = append(tenantApts, row.ApartmentID)
		}
	}
	if payer {
		return nil
	}
	for _, apartmentID := range tenantApts {
		if LandlordPresent(membersByApartment[apartmentID]) {
			return ErrTenantCannotPurchase
		}
	}
	return nil
}
