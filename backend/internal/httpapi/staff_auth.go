// Вход по логину и паролю, ограничение попыток и создание cookie.
package httpapi

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/auth"
)

func registerStaffAuth(mux *http.ServeMux, store auth.Store) {
	// Bound expensive password derivations independently of client addresses.
	// Ограничиваем число одновременных дорогих проверок пароля.
	permits := make(chan struct{}, 2)
	limiter := &loginLimiter{}
	mux.HandleFunc("POST /api/staff/login", func(w http.ResponseWriter, r *http.Request) {
		if !limiter.allow(time.Now()) {
			w.Header().Set("Retry-After", "60")
			fail(w, 429, "Повторите попытку позже")
			return
		}
		if r.Header.Get("X-Otklik-Request") != "1" {
			fail(w, 403, "Запрос отклонён")
			return
		}
		select {
		case permits <- struct{}{}:
			defer func() { <-permits }()
		default:
			fail(w, 429, "Повторите попытку позже")
			return
		}
		var input struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if !readJSON(w, r, &input) {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		// Проверяем учётные данные и создаём сессию.
		employee, token, err := store.Login(ctx, input.Username, input.Password)
		if err != nil {
			fail(w, 401, "Неверные учётные данные")
			return
		}
		// Передаём секретный токен браузеру в защищённой cookie.
		http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: token, Path: "/api/staff", HttpOnly: true,
			Secure: r.TLS != nil || !(strings.HasPrefix(r.Host, "127.0.0.1:") || strings.HasPrefix(r.Host, "localhost:")), SameSite: http.SameSiteStrictMode, MaxAge: 8 * 60 * 60})
		writeJSON(w, 200, employee)
	})
	registerStaffSessionRoutes(mux, store)
}
