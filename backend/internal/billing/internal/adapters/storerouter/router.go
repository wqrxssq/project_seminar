// Package storerouter sends a receipt to the App Store or Google Play adapter.
package storerouter

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
)

var _ app.StoreVerifier = (*Router)(nil)

// Router picks the store adapter named by the client.
type Router struct {
	apple  app.StoreVerifier
	google app.StoreVerifier
}

func New(apple, google app.StoreVerifier) *Router {
	return &Router{apple: apple, google: google}
}

func (r *Router) Verify(ctx context.Context, store domain.Store, receipt string) (bool, error) {
	switch store {
	case domain.StoreAppStore:
		return r.apple.Verify(ctx, store, receipt)
	case domain.StoreGooglePlay:
		return r.google.Verify(ctx, store, receipt)
	default:
		return false, fmt.Errorf("%w: %q", domain.ErrInvalidStore, store)
	}
}
