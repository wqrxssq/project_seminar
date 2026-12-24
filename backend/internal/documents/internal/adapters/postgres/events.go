package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/domain"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/outbox"
)

var _ app.Events = (*Events)(nil)

// Events appends document.dated to the outbox on the current transaction.
type Events struct {
	outbox *outbox.Store
}

func NewEvents(store *outbox.Store) *Events {
	return &Events{outbox: store}
}

func (e *Events) DocumentDated(ctx context.Context, doc domain.Document) error {
	payload, err := json.Marshal(map[string]any{
		"document_id":       string(doc.ID),
		"apartment_id":      string(doc.ApartmentID),
		"expires_on":        string(doc.ExpiresOn),
		"visibility":        string(doc.Visibility),
		"author_user_id":    string(doc.AuthorUserID),
		"author_role":       string(doc.AuthorRole),
		"tenant_generation": doc.TenantGeneration,
		"deleted":           doc.Deleted,
	})
	if err != nil {
		return fmt.Errorf("encode document.dated: %w", err)
	}
	return e.outbox.Append(ctx, outbox.Event{ID: uuid.New(), Type: app.EventDocumentDated, Payload: payload})
}
