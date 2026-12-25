// Package ids issues calendar task UUIDs. Domain stays free of the uuid library.
package ids

import (
	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/domain"
)

var _ app.IDGenerator = Generator{}

// Generator issues random task ids.
type Generator struct{}

func New() Generator { return Generator{} }

func (Generator) NewTaskID() domain.TaskID {
	return domain.TaskID(uuid.NewString())
}
