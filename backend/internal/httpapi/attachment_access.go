// Проверка прав доступа к вложениям по трек-номеру или полномочиям сотрудника.
package httpapi

import (
	"github.com/anatolyevichdan-glitch/tochka/backend/internal/appeals"
	"github.com/anatolyevichdan-glitch/tochka/backend/internal/auth"
	"net/http"
	"strings"
)

func attachmentAccess(w http.ResponseWriter, r *http.Request, store appeals.Store) (string, string, bool) {
	appealID, employeeID := r.PathValue("id"), ""
	if appealID == "" {
		appeal, err := store.ByTracking(r.Context(), strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		if err != nil {
			fail(w, 404, "Обращение недоступно")
			return "", "", false
		}
		appealID = appeal.ID
	} else {
		cookie, err := r.Cookie(sessionCookie)
		if err != nil {
			fail(w, 401, "Войдите в кабинет")
			return "", "", false
		}
		e, err := (auth.Store{Pool: store.Pool}).Authenticate(r.Context(), cookie.Value)
		if err != nil || !expertRole(e.Role) {
			fail(w, 403, "Недостаточно прав")
			return "", "", false
		}
		employeeID = e.ID
		if !uuidPattern.MatchString(appealID) {
			fail(w, 400, "Некорректное обращение")
			return "", "", false
		}
	}
	return appealID, employeeID, true
}
