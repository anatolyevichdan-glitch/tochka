// Динамика количества обращений по дням за последние 30 дней.
package httpapi

import (
	"net/http"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/auth"
)

func registerStaffDaily(mux *http.ServeMux, store auth.Store) {
	mux.HandleFunc("GET /api/staff/statistics/daily", staffHandler(store, []string{"admin", "analyst"}, func(w http.ResponseWriter, r *http.Request, _ auth.Employee) {
		// Группируем записи по датам UTC и подсчитываем количество.
		rows, err := store.Pool.Query(r.Context(), `SELECT to_char(created_at AT TIME ZONE 'UTC','YYYY-MM-DD'),count(*) FROM appeals
			WHERE created_at>=now()-interval '30 days' GROUP BY 1 ORDER BY 1`)
		if err != nil {
			fail(w, 503, "Динамика недоступна")
			return
		}
		defer rows.Close()
		type day struct {
			Day   string `json:"day"`
			Count int64  `json:"count"`
		}
		result := make([]day, 0)
		for rows.Next() {
			var item day
			if err = rows.Scan(&item.Day, &item.Count); err != nil {
				fail(w, 503, "Динамика недоступна")
				return
			}
			result = append(result, item)
		}
		if rows.Err() != nil {
			fail(w, 503, "Динамика недоступна")
			return
		}
		writeJSON(w, 200, result)
	}))
}
