// Package stubdebug exposes local-only seams for the calendar clock and inbox.
// Gateway never proxies these routes.
package stubdebug

import (
	"encoding/json"
	"net/http"

	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/adapters/clock"
	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/domain"
)

// New returns debug routes. Call only when CALENDAR_STUB_DEBUG is true.
func New(clk *clock.Clock, inbox *app.Inbox, sweep *app.Sweep, due *app.RequestDue) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /debug/today", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Today string `json:"today"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		if body.Today == "" {
			clk.SetToday("")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		day, err := domain.ParseDate(body.Today)
		if err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		clk.SetToday(day)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /debug/due", func(w http.ResponseWriter, r *http.Request) {
		if err := sweep.Handle(r.Context()); err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		if err := due.Handle(r.Context()); err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /debug/document-dated", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			DocumentID       string `json:"document_id"`
			ApartmentID      string `json:"apartment_id"`
			ExpiresOn        string `json:"expires_on"`
			Visibility       string `json:"visibility"`
			AuthorUserID     string `json:"author_user_id"`
			AuthorRole       string `json:"author_role"`
			TenantGeneration int    `json:"tenant_generation"`
			Deleted          bool   `json:"deleted"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		if err := inbox.ApplyDocumentDated(r.Context(), app.DocumentDated{
			DocumentID: body.DocumentID, ApartmentID: body.ApartmentID, ExpiresOn: body.ExpiresOn,
			Visibility: body.Visibility, AuthorUserID: body.AuthorUserID, AuthorRole: body.AuthorRole,
			TenantGeneration: body.TenantGeneration, Deleted: body.Deleted,
		}); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /debug/payment-settled", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			ApartmentID string `json:"apartment_id"`
			Month       string `json:"month"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		if err := inbox.PaymentSettled(r.Context(), body.ApartmentID, body.Month); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}
