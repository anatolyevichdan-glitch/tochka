// Очередь обращений с сортировкой по приоритету и фильтрацией по правам.
package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/auth"
)

type staffAppeal struct {
	ID                string    `json:"id"`
	Category          string    `json:"category"`
	Status            string    `json:"status"`
	Priority          string    `json:"priority"`
	ExpertID          string    `json:"expertId"`
	Description       string    `json:"description,omitempty"`
	CreatedAt         time.Time `json:"createdAt"`
	SuggestedCategory string    `json:"suggestedCategory"`
	CrisisHint        bool      `json:"crisisHint"`
	PreferredExpertID string    `json:"preferredExpertId"`
}

func registerStaffQueue(mux *http.ServeMux, store auth.Store) {
	roles := []string{"operator", "psychologist", "lawyer", "conflictologist"}
	mux.HandleFunc("GET /api/staff/appeals", staffHandler(store, roles, func(w http.ResponseWriter, r *http.Request, employee auth.Employee) {
		offset:=0
		if value:=r.URL.Query().Get("offset");value!=""{var err error;offset,err=strconv.Atoi(value);if err!=nil||offset<0||offset>1000000{fail(w,400,"Некорректная страница очереди");return}}
		// SQL ограничивает доступ специалиста назначенными обращениями и скрывает описание от оператора.
		rows, err := store.Pool.Query(r.Context(), `SELECT a.id, a.category, a.status, a.priority,
			COALESCE(a.expert_id::text, ''), CASE WHEN $2 THEN a.description ELSE '' END, a.created_at, a.suggested_category, a.crisis_hint,COALESCE(a.preferred_expert_id::text,'')
			FROM appeals a WHERE NOT $2 OR a.expert_id = $1::uuid OR EXISTS
			(SELECT 1 FROM appeal_colleagues c WHERE c.appeal_id = a.id AND c.employee_id = $1::uuid)
			ORDER BY CASE WHEN a.status='closed' THEN 2 WHEN a.status='new' THEN 0 ELSE 1 END,
			CASE a.priority WHEN 'urgent' THEN 0 WHEN 'normal' THEN 1 ELSE 2 END, a.created_at DESC,a.id DESC
			LIMIT 500 OFFSET $3`, employee.ID, expertRole(employee.Role),offset)
		if err != nil {
			fail(w, 503, "Очередь недоступна")
			return
		}
		defer rows.Close()
		result := make([]staffAppeal, 0)
		for rows.Next() {
			var item staffAppeal
			if err = rows.Scan(&item.ID, &item.Category, &item.Status, &item.Priority, &item.ExpertID, &item.Description, &item.CreatedAt, &item.SuggestedCategory, &item.CrisisHint, &item.PreferredExpertID); err != nil {
				fail(w, 503, "Очередь недоступна")
				return
			}
			result = append(result, item)
		}
		if rows.Err() != nil {
			fail(w, 503, "Очередь недоступна")
			return
		}
		writeJSON(w, 200, result)
	}))
	registerStaffExperts(mux,store,roles)
}
