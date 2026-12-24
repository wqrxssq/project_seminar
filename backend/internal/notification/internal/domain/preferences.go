package domain

import (
	"crypto/sha256"
	"encoding/hex"
)

// Type is one FR-13 push switch.
type Type string

const (
	TypeReadings          Type = "readings"
	TypePayments          Type = "payments"
	TypeMaintenance       Type = "maintenance"
	TypeDocumentDeadlines Type = "document_deadlines"
)

// ParseType accepts the four FR-13 switches.
func ParseType(raw string) (Type, error) {
	switch Type(raw) {
	case TypeReadings, TypePayments, TypeMaintenance, TypeDocumentDeadlines:
		return Type(raw), nil
	default:
		return "", ErrInvalidType
	}
}

// Preferences are the four independent type switches. A new user has all on.
type Preferences struct {
	Readings          bool
	Payments          bool
	Maintenance       bool
	DocumentDeadlines bool
}

// DefaultPreferences is the row a new user sees before any PATCH.
func DefaultPreferences() Preferences {
	return Preferences{Readings: true, Payments: true, Maintenance: true, DocumentDeadlines: true}
}

// Enabled reports whether this type may be delivered.
func (p Preferences) Enabled(kind Type) bool {
	switch kind {
	case TypeReadings:
		return p.Readings
	case TypePayments:
		return p.Payments
	case TypeMaintenance:
		return p.Maintenance
	case TypeDocumentDeadlines:
		return p.DocumentDeadlines
	default:
		return false
	}
}

// Patch applies omitted-field semantics: a nil pointer leaves the stored value.
func (p Preferences) Patch(readings, payments, maintenance, documents *bool) Preferences {
	if readings != nil {
		p.Readings = *readings
	}
	if payments != nil {
		p.Payments = *payments
	}
	if maintenance != nil {
		p.Maintenance = *maintenance
	}
	if documents != nil {
		p.DocumentDeadlines = *documents
	}
	return p
}

// Device is one stored push token. Notification never logs the token.
type Device struct {
	Platform  string
	PushToken string
	Timezone  string
}

// CollapseID is the provider collapse id for one unique delivery key.
// SHA-256 hex is 64 bytes, which is the APNs apns-collapse-id limit.
func CollapseID(userID UserID, taskID TaskID, day Date, kind Type) string {
	sum := sha256.Sum256([]byte(string(userID) + ":" + string(taskID) + ":" + string(day) + ":" + string(kind)))
	return hex.EncodeToString(sum[:])
}

// Delivery is one recorded push.
type Delivery struct {
	UserID      UserID
	TaskID      TaskID
	LocalDueDay Date
	Type        Type
	CollapseID  string
}
