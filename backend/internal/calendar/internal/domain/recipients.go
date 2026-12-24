package domain

// Recipients returns who should be notified now. Closed tenant members are
// already absent from members (c4 close tenant side step 4).
func Recipients(task Task, members []Member, fact DocumentFact, tenantGeneration int) []UserID {
	switch task.Kind {
	case KindReading:
		return readingRecipients(members)
	case KindPayment:
		return paymentRecipients(members)
	case KindMaintenance:
		return allMembers(members)
	case KindDocument:
		return documentRecipients(members, fact, tenantGeneration)
	default:
		return nil
	}
}

func readingRecipients(members []Member) []UserID {
	if ids := roleIDs(members, RoleTenant); len(ids) > 0 {
		return ids
	}
	return roleIDs(members, RoleResident)
}

func paymentRecipients(members []Member) []UserID {
	tenants := roleIDs(members, RoleTenant)
	landlords := roleIDs(members, RoleLandlord)
	residents := roleIDs(members, RoleResident)
	if len(tenants) > 0 && len(landlords) > 0 {
		return append(append([]UserID{}, tenants...), landlords...)
	}
	if len(tenants) > 0 {
		return tenants
	}
	if len(residents) > 0 {
		return residents
	}
	return landlords
}

func documentRecipients(members []Member, fact DocumentFact, tenantGeneration int) []UserID {
	if fact.Deleted || fact.DocumentID == "" {
		return nil
	}
	visible := visibleMembers(members, fact, tenantGeneration)
	return allMembers(visible)
}

func visibleMembers(members []Member, fact DocumentFact, tenantGeneration int) []Member {
	out := make([]Member, 0, len(members))
	for _, m := range members {
		if canSee(m, fact, tenantGeneration) {
			out = append(out, m)
		}
	}
	return out
}

func canSee(m Member, fact DocumentFact, tenantGeneration int) bool {
	if fact.Visibility == VisibilityOwnSide {
		if fact.AuthorRole == RoleTenant && fact.TenantGeneration != tenantGeneration {
			return false
		}
		return sameSide(m.Role, fact.AuthorRole)
	}
	if fact.AuthorRole == RoleTenant && fact.TenantGeneration != tenantGeneration && m.Role == RoleTenant {
		return false
	}
	return true
}

func sameSide(a, b Role) bool {
	if a == RoleResident {
		a = RoleLandlord
	}
	if b == RoleResident {
		b = RoleLandlord
	}
	return a == b
}

func roleIDs(members []Member, role Role) []UserID {
	out := make([]UserID, 0)
	for _, m := range members {
		if m.Role == role {
			out = append(out, m.UserID)
		}
	}
	return out
}

func allMembers(members []Member) []UserID {
	out := make([]UserID, 0, len(members))
	for _, m := range members {
		out = append(out, m.UserID)
	}
	return out
}
