// Обезличенная статистика и список сотрудников для администратора.
package httpapi

import (
	"net/http"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/auth"
)

func registerStaffAdmin(mux *http.ServeMux, store auth.Store) {
	mux.HandleFunc("GET /api/staff/statistics", staffHandler(store, []string{"admin", "analyst"}, func(w http.ResponseWriter, r *http.Request, _ auth.Employee) {
		// Группируем обращения по категории и статусу без чтения переписки.
		rows, err := store.Pool.Query(r.Context(), `SELECT category,status,count(*) FROM appeals GROUP BY category,status ORDER BY category,status`)
		if err != nil {
			fail(w, 503, "Статистика недоступна")
			return
		}
		defer rows.Close()
		type total struct {
			Category string `json:"category"`
			Status   string `json:"status"`
			Count    int64  `json:"count"`
		}
		result := make([]total, 0)
		for rows.Next() {
			var item total
			if err = rows.Scan(&item.Category, &item.Status, &item.Count); err != nil {
				fail(w, 503, "Статистика недоступна")
				return
			}
			result = append(result, item)
		}
		if rows.Err() != nil {
			fail(w, 503, "Статистика недоступна")
			return
		}
		writeJSON(w, 200, result)
	}))
	mux.HandleFunc("GET /api/staff/employees", staffHandler(store, []string{"admin"}, func(w http.ResponseWriter, r *http.Request, _ auth.Employee) {
		rows, err := store.Pool.Query(r.Context(), `SELECT id,username,display_name,role,active FROM employees ORDER BY display_name LIMIT 1000`)
		if err != nil {
			fail(w, 503, "Список недоступен")
			return
		}
		defer rows.Close()
		type person struct {
			auth.Employee
			Username string `json:"username"`
			Active   bool   `json:"active"`
		}
		result := make([]person, 0)
		for rows.Next() {
			var e person
			if err = rows.Scan(&e.ID, &e.Username, &e.Name, &e.Role, &e.Active); err != nil {
				fail(w, 503, "Список недоступен")
				return
			}
			result = append(result, e)
		}
		if rows.Err() != nil {
			fail(w, 503, "Список недоступен")
			return
		}
		writeJSON(w, 200, result)
	}))
	registerEmployeeWrite(mux, store)
}
