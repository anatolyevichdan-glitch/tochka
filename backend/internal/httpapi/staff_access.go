// Проверка сессии и роли сотрудника перед выполнением защищённого HTTP-обработчика.
package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/auth"
)

func expertRole(role string) bool {
	return role == "psychologist" || role == "lawyer" || role == "conflictologist"
}

func staffHandler(store auth.Store, roles []string, next func(http.ResponseWriter, *http.Request, auth.Employee)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" && r.Header.Get("X-Otklik-Request") != "1" {
			fail(w, 403, "Запрос отклонён")
			return
		}
		// Получаем токен сессии из cookie браузера.
		cookie, err := r.Cookie(sessionCookie)
		if err != nil {
			fail(w, 401, "Войдите в кабинет")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		// Проверяем токен по таблице staff_sessions.
		employee, err := store.Authenticate(ctx, cookie.Value)
		if err != nil {
			fail(w, 401, "Войдите в кабинет")
			return
		}
		// Проверяем, разрешена ли сотруднику запрошенная операция.
		for _, role := range roles {
			if employee.Role == role {
				next(w, r.WithContext(ctx), employee)
				return
			}
		}
		fail(w, 403, "Недостаточно прав")
	}
}
