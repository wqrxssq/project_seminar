package domain

// Member is one person currently in the apartment.
type Member struct {
	UserID UserID
	Role   Role
}

// CanSubmit reports whether role may submit readings for this occupancy (FR-10).
// A tenant side submits while any tenant remains. With no tenant, the resident
// submits. With neither tenant nor resident, the landlord side submits.
func CanSubmit(role Role, members []Member) bool {
	hasTenant := false
	hasResident := false
	for _, m := range members {
		switch m.Role {
		case RoleTenant:
			hasTenant = true
		case RoleResident:
			hasResident = true
		case RoleLandlord:
		}
	}
	if hasTenant {
		return role == RoleTenant
	}
	if hasResident {
		return role == RoleResident
	}
	return role == RoleLandlord
}
