// Обработка запроса оператором: передача специалисту или подключение коллеги.
package httpapi

import (
	"net/http"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/auth"
)

func registerRequestDecision(mux *http.ServeMux, store auth.Store) {
	mux.HandleFunc("PATCH /api/staff/requests/{id}", staffHandler(store, []string{"operator"}, func(w http.ResponseWriter, r *http.Request, _ auth.Employee) {
		var input struct {
			Approve bool `json:"approve"`
		}
		if !readJSON(w, r, &input) {
			return
		}
		if !uuidPattern.MatchString(r.PathValue("id")) {
			fail(w, 400, "Некорректный запрос")
			return
		}
		// Начинаем транзакцию, чтобы решение и назначение изменились вместе.
		tx, err := store.Pool.Begin(r.Context())
		if err != nil {
			fail(w, 503, "Решение недоступно")
			return
		}
		defer tx.Rollback(r.Context())
		var appeal, target, requester, kind string
		err = tx.QueryRow(r.Context(), `SELECT q.appeal_id,q.target_id,q.requester_id,q.kind FROM staff_requests q JOIN appeals a ON a.id=q.appeal_id
			WHERE q.id=$1 AND q.status='pending' AND a.status<>'closed' AND a.expert_id=q.requester_id FOR UPDATE OF q,a`, r.PathValue("id")).Scan(&appeal, &target, &requester, &kind)
		if err != nil {
			fail(w, 409, "Запрос уже обработан или обращение изменилось")
			return
		}
		status := "rejected"
		if input.Approve {
			var valid bool
			err = tx.QueryRow(r.Context(), `SELECT active AND role IN ('psychologist','lawyer','conflictologist') FROM employees WHERE id=$1 FOR SHARE`, target).Scan(&valid)
			if err != nil || !valid {
				fail(w, 409, "Специалист недоступен")
				return
			}
			// При передаче меняем ответственного, иначе добавляем коллегу.
			if kind == "transfer" {
				_, err = tx.Exec(r.Context(), `UPDATE appeals SET expert_id=$2 WHERE id=$1`, appeal, target)
			} else {
				_, err = tx.Exec(r.Context(), `INSERT INTO appeal_colleagues(appeal_id,employee_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, appeal, target)
			}
			if err != nil {
				fail(w, 503, "Решение не сохранено")
				return
			}
			status = "approved"
		}
		// Записываем итоговый статус запроса.
		_, err = tx.Exec(r.Context(), `UPDATE staff_requests SET status=$2 WHERE id=$1`, r.PathValue("id"), status)
		if err != nil {
			fail(w, 503, "Решение не сохранено")
			return
		}
		if err = tx.Commit(r.Context()); err != nil {
			fail(w, 503, "Решение не сохранено")
			return
		}
		writeJSON(w, 200, map[string]string{"status": status})
	}))
}
