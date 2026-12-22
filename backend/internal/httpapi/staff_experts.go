// Получение списка специалистов, доступных для назначения.
package httpapi
import("net/http";"github.com/anatolyevichdan-glitch/tochka/backend/internal/auth")
func registerStaffExperts(mux *http.ServeMux,store auth.Store,roles []string){
	mux.HandleFunc("GET /api/staff/experts", staffHandler(store, roles, func(w http.ResponseWriter, r *http.Request, _ auth.Employee) {
		rows, err := store.Pool.Query(r.Context(), `SELECT e.id, e.display_name, e.role, count(a.id)
			FROM employees e LEFT JOIN appeals a ON a.expert_id = e.id AND a.status <> 'closed'
			WHERE e.active AND e.role IN ('psychologist','lawyer','conflictologist') GROUP BY e.id ORDER BY count(a.id), e.display_name`)
		if err != nil {
			fail(w, 503, "Список недоступен")
			return
		}
		defer rows.Close()
		type expert struct {
			auth.Employee
			Workload int `json:"workload"`
		}
		result := make([]expert, 0)
		for rows.Next() {
			var e expert
			if err = rows.Scan(&e.ID, &e.Name, &e.Role, &e.Workload); err != nil {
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
}
