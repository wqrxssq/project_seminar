// Package ids issues document UUIDs. Domain stays free of the uuid library.
package ids

import (
	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/domain"
)

var _ app.IDGenerator = Generator{}

// Generator issues random document ids.
type Generator struct{}

func New() Generator { return Generator{} }

func (Generator) NewDocumentID() domain.DocumentID {
	return domain.DocumentID(uuid.NewString())
}
