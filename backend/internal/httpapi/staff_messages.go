// Маршруты переписки сотрудников с проверкой роли и доступа к конкретному обращению.
package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/appeals"
	"github.com/anatolyevichdan-glitch/tochka/backend/internal/auth"
)

func registerStaffMessages(mux *http.ServeMux, store auth.Store) {
	handler := staffHandler(store, []string{"psychologist", "lawyer", "conflictologist"}, func(w http.ResponseWriter, r *http.Request, e auth.Employee) {
		id := r.PathValue("id")
		if !uuidPattern.MatchString(id) {
			fail(w, 400, "Некорректное обращение")
			return
		}
		db := appeals.Store{Pool: store.Pool}
		var result any
		var err error
		status := 200
		if r.Method == "GET" {
			after := int64(0)
			if value := r.URL.Query().Get("after"); value != "" {
				after, err = strconv.ParseInt(value, 10, 64)
			}
			if err != nil {
				fail(w, 400, "Некорректный курсор")
				return
			}
			result, err = db.ExpertHistory(r.Context(), id, e.ID, after)
		} else {
			var input struct {
				Text string `json:"text"`
				Kind string `json:"kind"`
			}
			if !readJSON(w, r, &input) {
				return
			}
			if input.Kind == "" {
				input.Kind = "message"
			}
			result, err = db.ExpertMessage(r.Context(), id, e.ID, input.Kind, appeals.MessageInput{Text: input.Text})
			status = 201
		}
		switch {
		case errors.Is(err, appeals.ErrInvalid):
			fail(w, 400, "Проверьте сообщение")
		case errors.Is(err, appeals.ErrNotFound):
			fail(w, 404, "Обращение недоступно")
		case errors.Is(err, appeals.ErrClosed):
			fail(w, 409, "Обращение завершено")
		case err != nil:
			fail(w, 503, "Переписка недоступна")
		default:
			writeJSON(w, status, result)
		}
	})
	mux.HandleFunc("GET /api/staff/appeals/{id}/messages", handler)
	mux.HandleFunc("POST /api/staff/appeals/{id}/messages", handler)
}
