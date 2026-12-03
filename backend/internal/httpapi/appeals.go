package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/appeals"
)

func New(store appeals.Store) http.Handler {
	mux := http.NewServeMux()
	registerMessages(mux, store)
	mux.HandleFunc("POST /api/appeals", func(w http.ResponseWriter, r *http.Request) {
		var input appeals.Input
		if !readJSON(w, r, &input) {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		created, err := store.Create(ctx, input)
		if errors.Is(err, appeals.ErrInvalid) {
			fail(w, http.StatusBadRequest, "Проверьте категорию и описание от 10 до 2500 символов")
			return
		}
		if err != nil {
			fail(w, http.StatusServiceUnavailable, "Сервис временно недоступен")
			return
		}
		writeJSON(w, http.StatusCreated, created)
	})
	mux.HandleFunc("POST /api/appeals/check", checkAppeal(store))
	return mux
}

func checkAppeal(store appeals.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Number string `json:"trackingNumber"`
		}
		if !readJSON(w, r, &input) {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		appeal, err := store.ByTracking(ctx, input.Number)
		if errors.Is(err, appeals.ErrNotFound) {
			fail(w, http.StatusNotFound, "Обращение не найдено")
			return
		}
		if err != nil {
			fail(w, http.StatusServiceUnavailable, "Сервис временно недоступен")
			return
		}
		writeJSON(w, http.StatusOK, appeal)
	}
}
