package domain

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const maxNameLen = 200

// Kind is a product meter type. Custom carries a caller-supplied name.
type Kind string

const (
	KindElectricity Kind = "electricity"
	KindColdWater   Kind = "cold_water"
	KindHotWater    Kind = "hot_water"
	KindGas         Kind = "gas"
	KindCustom      Kind = "custom"
)

// Meter is one counter in an apartment passport.
type Meter struct {
	ID          MeterID
	ApartmentID ApartmentID
	Kind        Kind
	Name        string
}

// ParseKind accepts the five FR-9 kinds.
func ParseKind(raw string) (Kind, error) {
	switch Kind(raw) {
	case KindElectricity, KindColdWater, KindHotWater, KindGas, KindCustom:
		return Kind(raw), nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidKind, raw)
	}
}

// NewMeter builds a meter. Custom requires a non-empty name after trim.
func NewMeter(id MeterID, apartmentID ApartmentID, kind Kind, name string) (Meter, error) {
	if id == "" {
		return Meter{}, ErrInvalidMeterID
	}
	if apartmentID == "" {
		return Meter{}, ErrInvalidApartmentID
	}
	if _, err := ParseKind(string(kind)); err != nil {
		return Meter{}, err
	}
	trimmed := strings.TrimSpace(name)
	if utf8.RuneCountInString(trimmed) > maxNameLen {
		return Meter{}, ErrInvalidName
	}
	if kind == KindCustom && trimmed == "" {
		return Meter{}, ErrInvalidName
	}
	return Meter{ID: id, ApartmentID: apartmentID, Kind: kind, Name: trimmed}, nil
}
