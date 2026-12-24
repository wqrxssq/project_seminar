// Package stubdebug exposes local-only delivery listing and clock override.
package stubdebug

import (
	"encoding/json"
	"net/http"

	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/adapters/clock"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/app"
)

// New returns debug routes. Call only when NOTIFICATION_STUB_DEBUG is true.
func New(clk *clock.Clock, store app.Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /debug/today", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Today string `json:"today"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		if err := clk.SetToday(body.Today); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /debug/deliveries", func(w http.ResponseWriter, r *http.Request) {
		rows, err := store.ListDeliveries(r.Context())
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		out := make([]map[string]string, 0, len(rows))
		for i := range rows {
			row := rows[i]
			out = append(out, map[string]string{
				"user_id": string(row.UserID), "task_id": string(row.TaskID),
				"local_due_day": string(row.LocalDueDay), "type": string(row.Type),
				"collapse_id": row.CollapseID,
			})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"deliveries": out})
	})
	return mux
}
