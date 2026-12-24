package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
)

const (
	// MaxPhotoBytes is the FR-10 / NFR-15 cap.
	MaxPhotoBytes   = 20 << 20
	purposePhoto    = "reading_photo"
	statusReserved  = "reserved"
	statusCommitted = "committed"
	statusRejected  = "rejected"
	jpegType        = "image/jpeg"
	pngType         = "image/png"
)

var (
	// ErrInvalidUserID is returned when a user id is not a UUID.
	ErrInvalidUserID = errors.New("invalid user id")
	// ErrInvalidApartmentID is returned when an apartment id is not a UUID.
	ErrInvalidApartmentID = errors.New("invalid apartment id")
	// ErrInvalidObjectID is returned when an object id is not a UUID.
	ErrInvalidObjectID = errors.New("invalid object id")
	// ErrInvalidPurpose is returned when the reservation purpose is unknown.
	ErrInvalidPurpose = errors.New("invalid purpose")
	// ErrPhotoType is returned when the bytes are not JPEG or PNG.
	ErrPhotoType = errors.New("photo type rejected")
	// ErrPhotoTooLarge is returned when the object is larger than 20 MB.
	ErrPhotoTooLarge = errors.New("photo too large")
	// ErrSizeMismatch is returned when uploaded bytes do not match the reservation.
	ErrSizeMismatch = errors.New("photo size mismatch")
	// ErrNotMember is returned when membership refuses access.
	ErrNotMember = errors.New("not a member")
	// ErrObjectNotFound is returned when the object is missing or not committed.
	ErrObjectNotFound = errors.New("object not found")
	// ErrNotReserved is returned when completion is asked for a finished object.
	ErrNotReserved = errors.New("object is not reserved")
)

var uuidRE = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// UserID is the access-token subject.
type UserID string

// ParseUserID accepts a UUID subject.
func ParseUserID(raw string) (UserID, error) {
	if !uuidRE.MatchString(raw) {
		return "", ErrInvalidUserID
	}
	return UserID(raw), nil
}

// ApartmentID is issued by passport.
type ApartmentID string

// ParseApartmentID accepts a UUID apartment id.
func ParseApartmentID(raw string) (ApartmentID, error) {
	if !uuidRE.MatchString(raw) {
		return "", ErrInvalidApartmentID
	}
	return ApartmentID(raw), nil
}

// ObjectID is issued by media at reservation.
type ObjectID string

// ParseObjectID accepts a UUID object id.
func ParseObjectID(raw string) (ObjectID, error) {
	if !uuidRE.MatchString(raw) {
		return "", ErrInvalidObjectID
	}
	return ObjectID(raw), nil
}

// Object is one reserved or committed file.
type Object struct {
	ID           ObjectID
	ApartmentID  ApartmentID
	Purpose      string
	Key          string
	ContentType  string
	DeclaredSize int64
	ActualSize   int64
	SHA256       string
	Status       string
	RejectReason string
}

// ParsePhotoType accepts JPEG or PNG. PDF is rejected for a reading photo.
func ParsePhotoType(contentType string) (string, error) {
	switch contentType {
	case jpegType, pngType:
		return contentType, nil
	default:
		return "", fmt.Errorf("%w: photo must be JPEG or PNG", ErrPhotoType)
	}
}

// ParseDeclaredSize accepts 1..20MB.
func ParseDeclaredSize(n int64) (int64, error) {
	if n < 1 {
		return 0, fmt.Errorf("%w: photo is empty", ErrSizeMismatch)
	}
	if n > MaxPhotoBytes {
		return 0, fmt.Errorf("%w: photo is larger than 20 MB", ErrPhotoTooLarge)
	}
	return n, nil
}

// NewReserved builds a pending reading photo.
func NewReserved(id ObjectID, apartmentID ApartmentID, purpose, contentType string, size int64) (Object, error) {
	if id == "" {
		return Object{}, ErrInvalidObjectID
	}
	if apartmentID == "" {
		return Object{}, ErrInvalidApartmentID
	}
	if purpose != purposePhoto {
		return Object{}, ErrInvalidPurpose
	}
	contentType, err := ParsePhotoType(contentType)
	if err != nil {
		return Object{}, err
	}
	size, err = ParseDeclaredSize(size)
	if err != nil {
		return Object{}, err
	}
	return Object{
		ID:           id,
		ApartmentID:  apartmentID,
		Purpose:      purpose,
		Key:          DraftKey(id),
		ContentType:  contentType,
		DeclaredSize: size,
		Status:       statusReserved,
	}, nil
}

// SniffType returns image/jpeg or image/png from magic bytes.
func SniffType(header []byte) (string, error) {
	if len(header) >= 3 && header[0] == 0xff && header[1] == 0xd8 && header[2] == 0xff {
		return jpegType, nil
	}
	if len(header) >= 8 &&
		header[0] == 0x89 && header[1] == 0x50 && header[2] == 0x4e && header[3] == 0x47 &&
		header[4] == 0x0d && header[5] == 0x0a && header[6] == 0x1a && header[7] == 0x0a {
		return pngType, nil
	}
	return "", fmt.Errorf("%w: photo must be JPEG or PNG", ErrPhotoType)
}

// CheckBytes verifies size, sniffed type, and declared type. SHA-256 is of the bytes.
func CheckBytes(obj Object, body []byte) (actual int64, sum string, err error) {
	actual = int64(len(body))
	if actual > MaxPhotoBytes {
		return 0, "", fmt.Errorf("%w: photo is larger than 20 MB", ErrPhotoTooLarge)
	}
	if actual != obj.DeclaredSize {
		return 0, "", fmt.Errorf("%w: uploaded size does not match the reservation", ErrSizeMismatch)
	}
	sniffed, err := SniffType(body)
	if err != nil {
		return 0, "", err
	}
	if sniffed != obj.ContentType {
		return 0, "", fmt.Errorf("%w: photo must be JPEG or PNG", ErrPhotoType)
	}
	return actual, Digest(body), nil
}

// DraftKey is the presigned PUT target. The phone can still write it after commit.
func DraftKey(id ObjectID) string {
	return "objects/" + string(id)
}

// CommittedKey holds the bytes frozen at successful completion.
func CommittedKey(id ObjectID) string {
	return DraftKey(id) + "/committed"
}

// Digest is the hex SHA-256 of the object bytes.
func Digest(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// PurposeReadingPhoto is the R5 reservation purpose.
func PurposeReadingPhoto() string { return purposePhoto }

// StatusReserved is a reservation waiting for bytes.
func StatusReserved() string { return statusReserved }

// StatusCommitted is a checked object that may be downloaded.
func StatusCommitted() string { return statusCommitted }

// StatusRejected is a failed check. The previous reading stays.
func StatusRejected() string { return statusRejected }
