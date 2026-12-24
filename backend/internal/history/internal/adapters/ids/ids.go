// Package ids issues history UUIDs. Domain stays free of the uuid library.
package ids

import (
	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/domain"
)

var _ app.IDGenerator = Generator{}

// Generator issues random entry ids.
type Generator struct{}

func New() Generator { return Generator{} }

func (Generator) NewEntryID() domain.EntryID {
	return domain.EntryID(uuid.NewString())
}
