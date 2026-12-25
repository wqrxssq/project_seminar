// Package notifylive is the production store-notification parser.
// JWS verification and Pub/Sub OIDC land with STORE_ADAPTER=live on a stand (P1).
// Until then a live adapter without store credentials refuses every payload
// and does not treat unsigned JSON as a grant.
package notifylive

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
)

var _ app.NotificationParser = Parser{}

// Parser refuses notifications until live verification is configured.
type Parser struct {
	appleReady  bool
	googleReady bool
}

// Config holds whether live store credentials are present.
type Config struct {
	AppStoreToken     string
	GooglePlayToken   string
	GooglePlayPackage string
}

func New(cfg Config) Parser {
	return Parser{
		appleReady:  cfg.AppStoreToken != "",
		googleReady: cfg.GooglePlayToken != "" && cfg.GooglePlayPackage != "",
	}
}

func (p Parser) Parse(_ context.Context, store domain.Store, _ []byte, _ app.NotifyAuth) (domain.Notification, error) {
	switch store {
	case domain.StoreAppStore:
		if !p.appleReady {
			return domain.Notification{}, fmt.Errorf("%w: app store credentials missing", domain.ErrStoreUnavailable)
		}
	case domain.StoreGooglePlay:
		if !p.googleReady {
			return domain.Notification{}, fmt.Errorf("%w: google play credentials missing", domain.ErrStoreUnavailable)
		}
	default:
		return domain.Notification{}, fmt.Errorf("%w: %q", domain.ErrInvalidStore, store)
	}
	// Credentials alone are not enough: unsigned payloads must not grant Premium.
	return domain.Notification{}, fmt.Errorf("%w: live notification verification is not configured", domain.ErrStoreUnavailable)
}
