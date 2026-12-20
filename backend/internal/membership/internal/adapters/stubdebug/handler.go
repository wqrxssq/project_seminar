// Package stubdebug exposes local-only seams for Premium and invite expiry.
// It is not part of the public HTTP API; gateway never proxies these routes.
package stubdebug

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/adapters/premiumstub"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

// Invites expires a stored invite for e2e without waiting 7×24 hours.
type Invites interface {
	ExpireInvite(ctx context.Context, code string, expiresAt time.Time) error
}

// New returns debug routes. Call only when MEMBERSHIP_STUB_DEBUG is true.
func New(premium *premiumstub.Stub, invites Invites) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /debug/premium", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			UserID string `json:"user_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		userID, err := domain.ParseUserID(body.UserID)
		if err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		premium.Grant(userID)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /debug/invites/expire", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Code string `json:"code"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Code == "" {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		if err := invites.ExpireInvite(r.Context(), body.Code, time.Now().UTC().Add(-time.Hour)); err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}
