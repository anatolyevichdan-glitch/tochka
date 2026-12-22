// Создание запроса на передачу обращения или подключение коллеги, очередь запросов оператора.
package httpapi

import (
	"net/http"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/auth"
	"github.com/anatolyevichdan-glitch/tochka/backend/internal/identity"
)

func registerStaffRequests(mux *http.ServeMux, store auth.Store) {
	mux.HandleFunc("POST /api/staff/appeals/{id}/requests", staffHandler(store, []string{"psychologist", "lawyer", "conflictologist"}, func(w http.ResponseWriter, r *http.Request, e auth.Employee) {
		var input struct {
			Kind     string `json:"kind"`
			TargetID string `json:"targetId"`
		}
		if !readJSON(w, r, &input) {
			return
		}
		if !uuidPattern.MatchString(r.PathValue("id")) || !uuidPattern.MatchString(input.TargetID) || input.TargetID == e.ID || (input.Kind != "transfer" && input.Kind != "colleague") {
			fail(w, 400, "Проверьте запрос")
			return
		}
		id, err := identity.NewID()
		if err != nil {
			fail(w, 503, "Запрос недоступен")
			return
		}
		// Создаём запрос только для назначенного специалиста и доступного получателя.
		result, err := store.Pool.Exec(r.Context(), `INSERT INTO staff_requests(id,appeal_id,requester_id,target_id,kind)
			SELECT $1,a.id,$3,$4,$5 FROM appeals a WHERE a.id=$2 AND a.expert_id=$3 AND a.status<>'closed'
			AND EXISTS(SELECT 1 FROM employees e WHERE e.id=$4 AND e.active AND e.role IN ('psychologist','lawyer','conflictologist'))`, id, r.PathValue("id"), e.ID, input.TargetID, input.Kind)
		if err != nil {
			fail(w, 409, "Открытый запрос уже существует или данные недоступны")
			return
		}
		if result.RowsAffected() != 1 {
			fail(w, 404, "Обращение или специалист недоступны")
			return
		}
		writeJSON(w, 201, map[string]string{"id": id})
	}))
	mux.HandleFunc("GET /api/staff/requests", staffHandler(store, []string{"operator"}, func(w http.ResponseWriter, r *http.Request, _ auth.Employee) {
		// Получаем ожидающие решения запросы для оператора.
		rows, err := store.Pool.Query(r.Context(), `SELECT id,appeal_id,target_id,kind FROM staff_requests WHERE status='pending' ORDER BY created_at LIMIT 500`)
		if err != nil {
			fail(w, 503, "Запросы недоступны")
			return
		}
		defer rows.Close()
		type request struct {
			ID       string `json:"id"`
			AppealID string `json:"appealId"`
			TargetID string `json:"targetId"`
			Kind     string `json:"kind"`
		}
		result := make([]request, 0)
		for rows.Next() {
			var item request
			if err = rows.Scan(&item.ID, &item.AppealID, &item.TargetID, &item.Kind); err != nil {
				fail(w, 503, "Запросы недоступны")
				return
			}
			result = append(result, item)
		}
		if rows.Err() != nil {
			fail(w, 503, "Запросы недоступны")
			return
		}
		writeJSON(w, 200, result)
	}))
	registerRequestDecision(mux, store)
}
