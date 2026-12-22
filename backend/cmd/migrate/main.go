// Отдельная программа применения SQL-миграций до запуска API.
package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/database"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	// Подключаемся к PostgreSQL.
	pool, err := database.Open(ctx, os.Getenv("OTK_DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	// Запускаем подготовку структуры базы.
	if err = database.Migrate(ctx, pool); err != nil {
		log.Fatal(err)
	}
	log.Print("Database migrations applied")
}
