// Назначение специалиста оператором и изменение статуса ответственным специалистом.
package httpapi

import (
	"net/http"
	"regexp"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/auth"
)

var uuidPattern = regexp.MustCompile(`^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$`)

func registerStaffAssign(mux *http.ServeMux, store auth.Store) {
	mux.HandleFunc("PATCH /api/staff/appeals/{id}/routing", staffHandler(store, []string{"operator"}, func(w http.ResponseWriter, r *http.Request, _ auth.Employee) {
		var input struct {
			ExpertID string `json:"expertId"`
			Priority string `json:"priority"`
		}
		if !readJSON(w, r, &input) {
			return
		}
		if !uuidPattern.MatchString(r.PathValue("id")) || !uuidPattern.MatchString(input.ExpertID) ||
			(input.Priority != "urgent" && input.Priority != "normal" && input.Priority != "low") {
			fail(w, 400, "Проверьте специалиста и приоритет")
			return
		}
		// Привязываем обращение к активному специалисту и меняем приоритет.
		result, err := store.Pool.Exec(r.Context(), `UPDATE appeals SET expert_id = $2, priority = $3,
			status = CASE WHEN status = 'new' THEN 'waiting' ELSE status END
			WHERE id = $1 AND status <> 'closed' AND EXISTS
			(SELECT 1 FROM employees WHERE id=$2 AND active AND role IN ('psychologist','lawyer','conflictologist'))`, r.PathValue("id"), input.ExpertID, input.Priority)
		if err != nil {
			fail(w, 503, "Назначение недоступно")
			return
		}
		if result.RowsAffected() != 1 {
			fail(w, 409, "Обращение или специалист недоступны")
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	}))
	mux.HandleFunc("PATCH /api/staff/appeals/{id}/status", staffHandler(store, []string{"psychologist", "lawyer", "conflictologist"}, func(w http.ResponseWriter, r *http.Request, e auth.Employee) {
		var input struct {
			Status string `json:"status"`
		}
		if !readJSON(w, r, &input) {
			return
		}
		if !uuidPattern.MatchString(r.PathValue("id")) || (input.Status != "active" && input.Status != "closed") {
			fail(w, 400, "Проверьте статус")
			return
		}
		// Обновляем статус и дату завершения только для назначенного специалиста.
		result, err := store.Pool.Exec(r.Context(), `UPDATE appeals SET status=$3,
			closed_at=CASE WHEN $3='closed' THEN now() ELSE NULL END
			WHERE id=$1 AND expert_id=$2 AND status<>'closed'`, r.PathValue("id"), e.ID, input.Status)
		if err != nil {
			fail(w, 503, "Изменение недоступно")
			return
		}
		if result.RowsAffected() != 1 {
			fail(w, 404, "Обращение недоступно")
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	}))
}
