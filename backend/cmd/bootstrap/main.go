// Первичная настройка изолированного стенда. Пароль поступает из окружения.
package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/auth"
	"github.com/anatolyevichdan-glitch/tochka/backend/internal/database"
	"github.com/anatolyevichdan-glitch/tochka/backend/internal/identity"
)

func main() {
	password := os.Getenv("OTK_BOOTSTRAP_PASSWORD")
	if password == "" {
		log.Fatal("OTK_BOOTSTRAP_PASSWORD is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	pool, err := database.Open(ctx, os.Getenv("OTK_DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	tx, err := pool.Begin(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer tx.Rollback(ctx)
	for _, person := range []struct{ username, name, role string }{
		{"operator", "Оператор", "operator"},
		{"psychologist", "Психолог", "psychologist"},
		{"lawyer", "Юрист", "lawyer"},
		{"conflictologist", "Конфликтолог", "conflictologist"},
		{"admin", "Администратор", "admin"},
		{"analyst", "Аналитик", "analyst"},
	} {
		var exists bool
		if err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM employees WHERE username=$1)", person.username).Scan(&exists); err != nil {
			log.Fatal(err)
		}
		if exists {
			continue
		}
		hash, err := auth.HashPassword(password)
		if err != nil {
			log.Fatal("Invalid bootstrap password")
		}
		id, err := identity.NewID()
		if err != nil {
			log.Fatal(err)
		}
		_, err = tx.Exec(ctx, "INSERT INTO employees (id, username, display_name, role, password_hash) VALUES ($1,$2,$3,$4,$5) ON CONFLICT (username) DO NOTHING", id, person.username, person.name, person.role, hash)
		if err != nil {
			log.Fatal(err)
		}
	}
	if err = tx.Commit(ctx); err != nil {
		log.Fatal(err)
	}
	log.Print("Initial staff accounts ready")
}
