// HTTP API переписки заявителя: чтение истории и отправка сообщения.
package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/appeals"
)

func registerMessages(mux *http.ServeMux, store appeals.Store) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		// Извлекаем трек-номер из заголовка Authorization.
		authorization := strings.Fields(r.Header.Get("Authorization"))
		if len(authorization) != 2 || !strings.EqualFold(authorization[0], "Bearer") {
			w.Header().Set("WWW-Authenticate", "Bearer")
			fail(w, http.StatusUnauthorized, "Укажите номер обращения")
			return
		}
		var after int64
		var input appeals.MessageInput
		if r.Method == http.MethodGet {
			if cursor := r.URL.Query().Get("after"); cursor != "" {
				var err error
				after, err = strconv.ParseInt(cursor, 10, 64)
				if err != nil {
					fail(w, http.StatusBadRequest, "Некорректный курсор")
					return
				}
			}
		} else if !readJSON(w, r, &input) {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		var result any
		var err error
		status := http.StatusOK
		if r.Method == http.MethodGet {
			// Получаем историю после переданного курсора.
			result, err = store.Messages(ctx, authorization[1], after)
		} else {
			// Передаём сообщение в слой работы с БД.
			result, err = store.SendMessage(ctx, authorization[1], input)
			status = http.StatusCreated
		}
		switch {
		case errors.Is(err, appeals.ErrNotFound):
			fail(w, http.StatusNotFound, "Обращение не найдено")
		case errors.Is(err, appeals.ErrInvalid):
			fail(w, http.StatusBadRequest, "Проверьте текст сообщения и курсор")
		case errors.Is(err, appeals.ErrClosed):
			fail(w, http.StatusConflict, "Обращение завершено")
		case err != nil:
			fail(w, http.StatusServiceUnavailable, "Сервис временно недоступен")
		default:
			writeJSON(w, status, result)
		}
	}
	mux.HandleFunc("GET /api/appeals/messages", handler)
	mux.HandleFunc("POST /api/appeals/messages", handler)
}
