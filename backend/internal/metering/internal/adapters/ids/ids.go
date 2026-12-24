// Package ids issues meter UUIDs. Domain stays free of the uuid library.
package ids

import (
	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/domain"
)

var _ app.IDGenerator = Generator{}

// Generator issues random meter ids.
type Generator struct{}

func New() Generator { return Generator{} }

func (Generator) NewMeterID() domain.MeterID {
	return domain.MeterID(uuid.NewString())
}
