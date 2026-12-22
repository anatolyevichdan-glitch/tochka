// Изменение учётных записей сотрудников с проверкой прав администратора.
package httpapi

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/auth"
)

func registerEmployeeWrite(mux *http.ServeMux, store auth.Store) {
	handler := staffHandler(store, []string{"admin"}, func(w http.ResponseWriter, r *http.Request, admin auth.Employee) {
		var input employeeInput
		if !readJSON(w, r, &input) {
			return
		}
		input.Username = strings.TrimSpace(input.Username)
		input.Name = strings.TrimSpace(input.Name)
		validRole := input.Role == "operator" || input.Role == "admin" || input.Role == "analyst" || expertRole(input.Role)
		if !validRole || utf8.RuneCountInString(input.Name) < 2 || utf8.RuneCountInString(input.Name) > 100 || len(input.Username) < 3 || len(input.Username) > 80 {
			fail(w, 400, "Проверьте данные сотрудника")
			return
		}
		if r.Method == "POST" {
			createEmployee(w, r, store, input)
			return
		}
		id := r.PathValue("id")
		if !uuidPattern.MatchString(id) || input.Password != "" {
			fail(w, 400, "Некорректный запрос изменения")
			return
		}
		if id == admin.ID && (!input.Active || input.Role != "admin") {
			fail(w, 409, "Нельзя отключить свою административную запись")
			return
		}
		tx, err := store.Pool.Begin(r.Context())
		if err != nil {
			fail(w, 503, "Изменение недоступно")
			return
		}
		defer tx.Rollback(r.Context())
		result, err := tx.Exec(r.Context(), `UPDATE employees SET username=$2,display_name=$3,role=$4,active=$5 WHERE id=$1`, id, input.Username, input.Name, input.Role, input.Active)
		if err != nil {
			fail(w, 409, "Изменение не выполнено")
			return
		}
		if result.RowsAffected() != 1 {
			fail(w, 404, "Сотрудник не найден")
			return
		}
		_, err = tx.Exec(r.Context(), `DELETE FROM staff_sessions WHERE employee_id=$1`, id)
		if err != nil {
			fail(w, 503, "Не удалось отозвать сессии")
			return
		}
		if err = tx.Commit(r.Context()); err != nil {
			fail(w, 503, "Изменение не выполнено")
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	})
	mux.HandleFunc("POST /api/staff/employees", handler)
	mux.HandleFunc("PATCH /api/staff/employees/{id}", handler)
}
