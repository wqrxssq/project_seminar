// Package storefake accepts local receipts without App Store or Google Play.
// Compose uses this adapter: real store accounts are not registered.
package storefake

import (
	"context"
	"strings"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
)

const acceptPrefix = "ok:"

var _ app.StoreVerifier = Fake{}

// Fake treats a receipt that starts with "ok:" as a paid unique payload.
// Any other payload is a refused or cancelled store result.
type Fake struct{}

func New() Fake { return Fake{} }

func (Fake) Verify(_ context.Context, _ domain.Store, receipt string) (bool, error) {
	return strings.HasPrefix(receipt, acceptPrefix), nil
}
