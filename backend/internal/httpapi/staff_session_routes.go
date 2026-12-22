// Проверка текущей сессии и выход сотрудника из кабинета.
package httpapi

import (
	"context"
	"github.com/anatolyevichdan-glitch/tochka/backend/internal/auth"
	"net/http"
	"time"
)

const sessionCookie = "otklik_staff"

func registerStaffSessionRoutes(mux *http.ServeMux, store auth.Store) {
	mux.HandleFunc("GET /api/staff/me", func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookie)
		if err != nil {
			fail(w, 401, "Войдите в кабинет")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		employee, err := store.Authenticate(ctx, cookie.Value)
		if err != nil {
			fail(w, 401, "Войдите в кабинет")
			return
		}
		writeJSON(w, 200, employee)
	})
	mux.HandleFunc("POST /api/staff/logout", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Otklik-Request") != "1" {
			fail(w, 403, "Запрос отклонён")
			return
		}
		if cookie, err := r.Cookie(sessionCookie); err == nil {
			ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
			defer cancel()
			if err = store.Logout(ctx, cookie.Value); err != nil {
				fail(w, 503, "Сервис недоступен")
				return
			}
		}
		http.SetCookie(w, &http.Cookie{Name: sessionCookie, Path: "/api/staff", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteStrictMode})
		writeJSON(w, 200, map[string]bool{"ok": true})
	})
}
