// Утилита создания первого сотрудника по переменным окружения.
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
	username, name, role := os.Getenv("OTK_EMPLOYEE_USERNAME"), os.Getenv("OTK_EMPLOYEE_NAME"), os.Getenv("OTK_EMPLOYEE_ROLE")
	if len(username) < 3 || len(name) < 2 {
		log.Fatal("Set employee username and display name")
	}
	switch role {
	case "operator", "psychologist", "conflictologist", "lawyer", "admin", "analyst":
	default:
		log.Fatal("Invalid employee role")
	}
	// Хешируем пароль перед записью в БД.
	hash, err := auth.HashPassword(os.Getenv("OTK_EMPLOYEE_PASSWORD"))
	if err != nil {
		log.Fatal("Set OTK_EMPLOYEE_PASSWORD to a password of 12 to 256 bytes")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := database.Open(ctx, os.Getenv("OTK_DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	id, err := identity.NewID()
	if err != nil {
		log.Fatal("Cannot generate employee identity")
	}
	// Добавляем сотрудника параметризованным INSERT.
	_, err = pool.Exec(ctx, `INSERT INTO employees (id, username, display_name, role, password_hash)
		VALUES ($1, $2, $3, $4, $5)`, id, username, name, role, hash)
	if err != nil {
		log.Fatal("Cannot create employee; verify database and username uniqueness")
	}
	log.Print("Employee created")
}
