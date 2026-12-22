// HTTP-маршруты экстренной эскалации: сохранение контакта, выдача и использование токена.
package httpapi

import (
	"net/http"
	"strings"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/appeals"
	"github.com/anatolyevichdan-glitch/tochka/backend/internal/auth"
)

func registerEscalations(mux *http.ServeMux, store appeals.Store) {
	mux.HandleFunc("POST /api/appeals/escalation-contact", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Contact string `json:"contact"`
			Consent bool   `json:"consent"`
		}
		if !readJSON(w, r, &input) {
			return
		}
		if !input.Consent {
			fail(w, 400, "Необходимо явное согласие на передачу контакта")
			return
		}
		appeal, err := store.ByTracking(r.Context(), strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		if err != nil {
			fail(w, 404, "Обращение недоступно")
			return
		}
		if err = store.SaveContact(r.Context(), appeal.ID, input.Contact); err != nil {
			fail(w, 409, "Контакт не сохранён. Проверьте данные и доступность эскалации.")
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	})
	mux.HandleFunc("POST /api/staff/appeals/{id}/escalation", staffHandler(auth.Store{Pool: store.Pool}, []string{"operator"}, func(w http.ResponseWriter, r *http.Request, _ auth.Employee) {
		if !uuidPattern.MatchString(r.PathValue("id")) {
			fail(w, 400, "Некорректное обращение")
			return
		}
		token, err := store.IssueEscalation(r.Context(), r.PathValue("id"))
		if err != nil {
			fail(w, 409, "Нужны срочный приоритет, контакт с согласием заявителя и отсутствие действующего токена")
			return
		}
		writeJSON(w, 201, map[string]string{"token": token})
	}))
	mux.HandleFunc("POST /api/escalations/redeem", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Token string `json:"token"`
		}
		if !readJSON(w, r, &input) {
			return
		}
		contact, err := store.RedeemEscalation(r.Context(), input.Token)
		if err != nil {
			fail(w, 404, "Токен недоступен, истёк или уже использован")
			return
		}
		writeJSON(w, 200, map[string]string{"contact": contact})
	})
}
