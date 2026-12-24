package domain

const (
	// MaxFileBytes is the FR-14 / NFR-15 cap.
	MaxFileBytes = 20 << 20

	TypeContract Type = "contract"
	TypeReceipt  Type = "receipt"
	TypeWarranty Type = "warranty"
	TypeManual   Type = "manual"

	VisibilityBoth    Visibility = "both_sides"
	VisibilityOwnSide Visibility = "own_side"

	StatusAwaiting  Status = "awaiting_upload"
	StatusAvailable Status = "available"
)

// Type is the FR-14 document kind.
type Type string

// Visibility is both_sides or own_side.
type Visibility string

// Status is hidden until object.committed.
type Status string

// FileIntent is the declared JPEG, PNG, or PDF the phone will PUT.
type FileIntent struct {
	ContentType string
	ByteSize    int64
}

// ParseType accepts contract, receipt, warranty, or manual.
func ParseType(raw string) (Type, error) {
	switch Type(raw) {
	case TypeContract, TypeReceipt, TypeWarranty, TypeManual:
		return Type(raw), nil
	default:
		return "", ErrInvalidType
	}
}

// ParseVisibility defaults empty to both_sides.
func ParseVisibility(raw string) (Visibility, error) {
	if raw == "" {
		return VisibilityBoth, nil
	}
	switch Visibility(raw) {
	case VisibilityBoth, VisibilityOwnSide:
		return Visibility(raw), nil
	default:
		return "", ErrInvalidVisibility
	}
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

// Document is one archive row. Bytes live in media.
type Document struct {
	ID               DocumentID
	ApartmentID      ApartmentID
	Title            string
	Type             Type
	Visibility       Visibility
	ExpiresOn        Date
	AuthorUserID     UserID
	AuthorRole       Role
	TenantGeneration int
	ObjectID         ObjectID
	Status           Status
	Deleted          bool
}

// NewAwaiting builds a hidden document waiting for bytes.
func NewAwaiting(
	id DocumentID,
	apartmentID ApartmentID,
	title string,
	typ Type,
	visibility Visibility,
	expires Date,
	author UserID,
	role Role,
	generation int,
	objectID ObjectID,
) (Document, error) {
	title, err := ParseTitle(title)
	if err != nil {
		return Document{}, err
	}
	if generation < 1 {
		generation = 1
	}
	return Document{
		ID: id, ApartmentID: apartmentID, Title: title, Type: typ, Visibility: visibility,
		ExpiresOn: expires, AuthorUserID: author, AuthorRole: role, TenantGeneration: generation,
		ObjectID: objectID, Status: StatusAwaiting,
	}, nil
}

// Visible reports whether the current caller may see a committed document (FR-7, FR-14).
func Visible(doc Document, role Role, generation int) bool {
	if doc.Deleted || doc.Status != StatusAvailable {
		return false
	}
	if generation < 1 {
		generation = 1
	}
	authorLandlord := LandlordSide(doc.AuthorRole)
	callerLandlord := LandlordSide(role)
	if doc.Visibility == VisibilityOwnSide {
		if callerLandlord {
			return authorLandlord
		}
		return !authorLandlord && doc.TenantGeneration == generation
	}
	if callerLandlord {
		return true
	}
	if authorLandlord {
		return true
	}
	return doc.TenantGeneration == generation
}

// CanDelete is true for the author or any landlord-side member.
func CanDelete(doc Document, userID UserID, role Role) bool {
	if doc.AuthorUserID == userID {
		return true
	}
	return LandlordSide(role)
}
