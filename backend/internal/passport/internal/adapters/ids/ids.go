// Package ids issues apartment UUIDs. Domain stays free of the uuid library.
package ids

import (
	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

var _ app.IDGenerator = Generator{}

// Generator issues random apartment ids.
type Generator struct{}

func New() Generator { return Generator{} }

func (Generator) NewApartmentID() domain.ApartmentID {
	return domain.ApartmentID(uuid.NewString())
}

func (Generator) NewRoomID() domain.RoomID {
	return domain.RoomID(uuid.NewString())
}

func (Generator) NewApplianceID() domain.ApplianceID {
	return domain.ApplianceID(uuid.NewString())
}
