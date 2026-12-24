package domain

import "time"

const (
	// MaxFileBytes is the FR-12 / NFR-15 cap.
	MaxFileBytes = 20 << 20

	// StatusOpen is a month that is not closed.
	StatusOpen Status = "open"
	// StatusReceiptAttached still leaves a two-sided month open.
	StatusReceiptAttached Status = "receipt_attached"
	// StatusConfirmed closes the month.
	StatusConfirmed Status = "confirmed"
)

// Status is the month marker.
type Status string

// FileIntent is the declared JPEG, PNG, or PDF the phone will PUT.
type FileIntent struct {
	ContentType string
	ByteSize    int64
}

// ParseFileIntent accepts JPEG, PNG, or PDF up to 20 MB.
func ParseFileIntent(contentType string, byteSize int64) (FileIntent, error) {
	switch contentType {
	case "image/jpeg", "image/png", "application/pdf":
	default:
		return FileIntent{}, ErrFileType
	}
	if byteSize < 1 {
		return FileIntent{}, ErrInvalidFile
	}
	if byteSize > MaxFileBytes {
		return FileIntent{}, ErrFileTooLarge
	}
	return FileIntent{ContentType: contentType, ByteSize: byteSize}, nil
}

// Payment is one apartment month marker. Money is not transferred.
type Payment struct {
	ApartmentID     ApartmentID
	Month           Month
	Status          Status
	ReceiptObjectID ObjectID
	ConfirmedAt     time.Time
}

// Open is the marker of a month with no stored row.
func Open(apartmentID ApartmentID, month Month) Payment {
	return Payment{ApartmentID: apartmentID, Month: month, Status: StatusOpen}
}

// AttachReceipt records a committed receipt. A confirmed month stays confirmed.
func (p Payment) AttachReceipt(objectID ObjectID) Payment {
	p.ReceiptObjectID = objectID
	if p.Status != StatusConfirmed {
		p.Status = StatusReceiptAttached
	}
	return p
}

// Confirm closes the month.
func (p Payment) Confirm(at time.Time) Payment {
	p.Status = StatusConfirmed
	p.ConfirmedAt = at
	return p
}

// TwoSides is true when both a landlord side and a tenant are present.
func TwoSides(members []Member) bool {
	landlord, tenant := false, false
	for _, member := range members {
		if LandlordSide(member.Role) {
			landlord = true
		}
		if member.Role == RoleTenant {
			tenant = true
		}
	}
	return landlord && tenant
}
