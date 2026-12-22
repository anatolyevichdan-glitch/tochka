// Запуск HTTP-сервера, подключение PostgreSQL и регистрация маршрутов.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/appeals"
	"github.com/anatolyevichdan-glitch/tochka/backend/internal/database"
	"github.com/anatolyevichdan-glitch/tochka/backend/internal/httpapi"
	"github.com/jackc/pgx/v5/pgxpool"
)

func routes(pool *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()
	// Передаём пул соединений обработчикам запросов.
	appealRoutes := httpapi.New(appeals.Store{Pool: pool})
	mux.Handle("/api/appeals", appealRoutes)
	mux.Handle("/api/appeals/", appealRoutes)
	mux.Handle("/api/staff/", appealRoutes)
	mux.Handle("/api/escalations/", appealRoutes)
	mux.HandleFunc("GET /api/livez", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write([]byte("{\"status\":\"ok\"}\n"))
	})
	return mux
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// Подключаемся к базе по строке из окружения.
	pool, err := database.Open(ctx, os.Getenv("OTK_DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	startup, cancel := context.WithTimeout(ctx, 5*time.Second)
	// Проверяем наличие схемы БД до запуска API.
	_, err = pool.Exec(startup, "SELECT id FROM appeals LIMIT 0")
	cancel()
	if err != nil {
		log.Fatal("Apply database migrations before starting API")
	}
	address := os.Getenv("OTK_HTTP_ADDR")
	if address == "" {
		address = "127.0.0.1:8080"
	}
	handler := routes(pool)
	if root := os.Getenv("OTK_WEB_ROOT"); root != "" {
		handler = webRoutes(handler, root)
	}
	// Настраиваем адрес, обработчики и тайм-ауты сервера.
	server := &http.Server{
		Addr: address, Handler: handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			log.Print("HTTP shutdown failed")
			_ = server.Close()
		}
	}()
	log.Printf("Отклик API listening on %s", address)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	<-stopped
}
