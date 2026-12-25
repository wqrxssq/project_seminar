// Package stubdebug exposes a local-only seam for Premium expiry.
// It is not part of the public HTTP API; gateway never proxies these routes.
package stubdebug

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
)

// Entitlements expires a stored Premium row for e2e without waiting a month.
type Entitlements interface {
	ExpirePremium(ctx context.Context, userID domain.UserID, expiresAt time.Time) error
	GetRecord(ctx context.Context, userID domain.UserID) (domain.Record, error)
}

// New returns debug routes. Call only when BILLING_STUB_DEBUG is true.
func New(store Entitlements) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /debug/entitlements/expire", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			UserID string `json:"user_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.UserID == "" {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		userID, err := domain.ParseUserID(body.UserID)
		if err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		rec, err := store.GetRecord(r.Context(), userID)
		if err != nil || rec.Plan != domain.PlanPremium {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		if err := store.ExpirePremium(r.Context(), userID, time.Now().UTC().Add(-time.Hour)); err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}
