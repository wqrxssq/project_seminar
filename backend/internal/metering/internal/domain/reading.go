package domain

import (
	"fmt"
	"math"
	"time"
)

const (
	// MaxPhotoBytes is the FR-10 / NFR-15 cap.
	MaxPhotoBytes   = 20 << 20
	statusCommitted = "committed"
	statusAwaiting  = "awaiting_upload"
)

// PhotoIntent is the declared JPEG or PNG the phone will PUT.
type PhotoIntent struct {
	ContentType string
	ByteSize    int64
}

// ParsePhotoIntent accepts JPEG or PNG up to 20 MB. PDF is a type rejection.
func ParsePhotoIntent(contentType string, byteSize int64) (PhotoIntent, error) {
	if contentType == "application/pdf" || (contentType != "image/jpeg" && contentType != "image/png") {
		return PhotoIntent{}, fmt.Errorf("%w: photo must be JPEG or PNG", ErrPhotoType)
	}
	if byteSize < 1 {
		return PhotoIntent{}, fmt.Errorf("%w: photo is empty", ErrInvalidPhoto)
	}
	if byteSize > MaxPhotoBytes {
		return PhotoIntent{}, fmt.Errorf("%w: photo is larger than 20 MB", ErrPhotoTooLarge)
	}
	return PhotoIntent{ContentType: contentType, ByteSize: byteSize}, nil
}

// Reading is the current committed month row, or an awaiting photo submit.
type Reading struct {
	MeterID       MeterID
	Month         Month
	Value         float64
	ReadOn        string
	Status        string
	PhotoObjectID ObjectID
}

// ParseValue rejects NaN and Inf.
func ParseValue(v float64) (float64, error) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, ErrInvalidValue
	}
	return v, nil
}

// ParseReadOn accepts a calendar date YYYY-MM-DD.
func ParseReadOn(raw string) (string, error) {
	if !dateRE.MatchString(raw) {
		return "", ErrInvalidReadOn
	}
	if _, err := time.Parse("2006-01-02", raw); err != nil {
		return "", ErrInvalidReadOn
	}
	return raw, nil
}

// NewCommitted builds the current month row after a successful save.
func NewCommitted(meterID MeterID, month Month, value float64, readOn string, photo ObjectID) (Reading, error) {
	if meterID == "" {
		return Reading{}, ErrInvalidMeterID
	}
	if _, err := ParseMonth(string(month)); err != nil {
		return Reading{}, err
	}
	value, err := ParseValue(value)
	if err != nil {
		return Reading{}, err
	}
	readOn, err = ParseReadOn(readOn)
	if err != nil {
		return Reading{}, err
	}
	return Reading{
		MeterID:       meterID,
		Month:         month,
		Value:         value,
		ReadOn:        readOn,
		Status:        statusCommitted,
		PhotoObjectID: photo,
	}, nil
}

// NewAwaiting builds the uncommitted photo submit returned to the phone.
func NewAwaiting(meterID MeterID, month Month, value float64, readOn string, photo ObjectID) (Reading, error) {
	got, err := NewCommitted(meterID, month, value, readOn, photo)
	if err != nil {
		return Reading{}, err
	}
	if photo == "" {
		return Reading{}, ErrInvalidPhoto
	}
	got.Status = statusAwaiting
	return got, nil
}

// StatusCommitted is the saved month row.
func StatusCommitted() string { return statusCommitted }

// StatusAwaiting is a photo submit that is not yet a saved reading.
func StatusAwaiting() string { return statusAwaiting }
