package domain

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const maxNameRunes = 200

// Room is a named space of one apartment.
type Room struct {
	ID          RoomID
	ApartmentID ApartmentID
	Name        string
}

// NewRoom stores a trimmed name on the given apartment.
func NewRoom(id RoomID, apartmentID ApartmentID, name string) (Room, error) {
	if id == "" {
		return Room{}, ErrInvalidRoomID
	}
	if apartmentID == "" {
		return Room{}, ErrInvalidApartmentID
	}
	trimmed, err := ParseName(name)
	if err != nil {
		return Room{}, err
	}
	return Room{ID: id, ApartmentID: apartmentID, Name: trimmed}, nil
}

// Rename replaces the room name after the same trim and length check.
func (r Room) Rename(name string) (Room, error) {
	trimmed, err := ParseName(name)
	if err != nil {
		return Room{}, err
	}
	r.Name = trimmed
	return r, nil
}

// Appliance is bound to a room of the same apartment, or sits on the apartment.
type Appliance struct {
	ID          ApplianceID
	ApartmentID ApartmentID
	RoomID      *RoomID
	Name        string
}

// NewAppliance binds the appliance to room when room is non-nil.
func NewAppliance(id ApplianceID, apartmentID ApartmentID, name string, room *Room) (Appliance, error) {
	if id == "" {
		return Appliance{}, ErrInvalidApplianceID
	}
	if apartmentID == "" {
		return Appliance{}, ErrInvalidApartmentID
	}
	trimmed, err := ParseName(name)
	if err != nil {
		return Appliance{}, err
	}
	roomID, err := optionalRoomID(apartmentID, room)
	if err != nil {
		return Appliance{}, err
	}
	return Appliance{ID: id, ApartmentID: apartmentID, RoomID: roomID, Name: trimmed}, nil
}

func optionalRoomID(apartmentID ApartmentID, room *Room) (*RoomID, error) {
	if room == nil {
		return nil, nil //nolint:nilnil // unbound appliance has no room
	}
	return bindRoom(apartmentID, *room)
}

// Rewrite replaces the name and the room binding.
func (a Appliance) Rewrite(name string, room *Room) (Appliance, error) {
	trimmed, err := ParseName(name)
	if err != nil {
		return Appliance{}, err
	}
	roomID, err := optionalRoomID(a.ApartmentID, room)
	if err != nil {
		return Appliance{}, err
	}
	a.Name = trimmed
	a.RoomID = roomID
	return a, nil
}

// ParseName trims space and rejects an empty or oversized label.
func ParseName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" || utf8.RuneCountInString(name) > maxNameRunes {
		return "", fmt.Errorf("%w: %q", ErrInvalidName, raw)
	}
	return name, nil
}

func bindRoom(apartmentID ApartmentID, room Room) (*RoomID, error) {
	if room.ApartmentID != apartmentID {
		return nil, ErrRoomNotFound
	}
	id := room.ID
	return &id, nil
}
