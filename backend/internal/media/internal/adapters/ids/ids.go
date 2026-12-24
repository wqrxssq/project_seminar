// Package ids issues object UUIDs. Domain stays free of the uuid library.
package ids

import (
	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/domain"
)

var _ app.IDGenerator = Generator{}

// Generator issues random object ids.
type Generator struct{}

func New() Generator { return Generator{} }

func (Generator) NewObjectID() domain.ObjectID {
	return domain.ObjectID(uuid.NewString())
}
