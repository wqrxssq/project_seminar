package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/domain"
)

// Inbox appends feed rows from source facts. Closing a tenant side does not
// delete them.
type Inbox struct {
	store Store
	ids   IDGenerator
	clock Clock
	tx    TxManager
}

func NewInbox(store Store, ids IDGenerator, clock Clock, tx TxManager) *Inbox {
	return &Inbox{store: store, ids: ids, clock: clock, tx: tx}
}

func (uc *Inbox) ApplianceReplaced(ctx context.Context, rawApartmentID, name, sourceKey string) error {
	apartmentID, err := domain.ParseApartmentID(rawApartmentID)
	if err != nil {
		return err
	}
	return uc.append(ctx, apartmentID, domain.KindApplianceReplaced, domain.ApplianceText(name), sourceKey)
}

func (uc *Inbox) MaintenanceCompleted(ctx context.Context, rawApartmentID, title, sourceKey string) error {
	apartmentID, err := domain.ParseApartmentID(rawApartmentID)
	if err != nil {
		return err
	}
	return uc.append(ctx, apartmentID, domain.KindMaintenanceCompleted, domain.MaintenanceText(title), sourceKey)
}

func (uc *Inbox) PaymentSettled(ctx context.Context, rawApartmentID, month, sourceKey string) error {
	apartmentID, err := domain.ParseApartmentID(rawApartmentID)
	if err != nil {
		return err
	}
	return uc.append(ctx, apartmentID, domain.KindPaymentSettled, domain.PaymentText(month), sourceKey)
}

func (uc *Inbox) append(ctx context.Context, apartmentID domain.ApartmentID, kind domain.Kind, text, sourceKey string) error {
	entry := domain.Entry{
		ID: uc.ids.NewEntryID(), ApartmentID: apartmentID, Kind: kind,
		At: uc.clock.Now(), Text: text, SourceKey: sourceKey,
	}
	return uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.store.Insert(ctx, entry); err != nil {
			return fmt.Errorf("insert history: %w", err)
		}
		return nil
	})
}
