// Работа с employees и staff_sessions: вход, проверка и удаление сессии.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrCredentials = errors.New("invalid credentials")

type Employee struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

type Store struct{ Pool *pgxpool.Pool }

func (s Store) Login(ctx context.Context, username, password string) (Employee, string, error) {
	var employee Employee
	var encoded string
	// Ищем активную учётную запись по логину.
	err := s.Pool.QueryRow(ctx, `SELECT id, display_name, role, password_hash FROM employees
		WHERE username = $1 AND active`, username).Scan(&employee.ID, &employee.Name, &employee.Role, &encoded)
	// Perform the same password derivation for unknown accounts.
	if err != nil {
		encoded = "pbkdf2-sha256$600000$00000000000000000000000000000000$0000000000000000000000000000000000000000000000000000000000000000"
	}
	// Проверяем пароль независимо от результата поиска.
	valid := CheckPassword(encoded, password)
	if err != nil || !valid {
		return Employee{}, "", ErrCredentials
	}
	// Создаём случайный секрет сессии.
	secret := make([]byte, 32)
	if _, err = rand.Read(secret); err != nil {
		return Employee{}, "", err
	}
	token := hex.EncodeToString(secret)
	// Храним и ищем сессию по хешу токена.
	hash := sha256.Sum256([]byte(token))
	_, err = s.Pool.Exec(ctx, `INSERT INTO staff_sessions (token_hash, employee_id) VALUES ($1, $2)`, hash[:], employee.ID)
	return employee, token, err
}

func (s Store) Authenticate(ctx context.Context, token string) (Employee, error) {
	if len(token) != 64 {
		return Employee{}, ErrCredentials
	}
	// Храним и ищем сессию по хешу токена.
	hash := sha256.Sum256([]byte(token))
	var employee Employee
	// Ищем активную учётную запись по логину.
	err := s.Pool.QueryRow(ctx, `SELECT e.id, e.display_name, e.role FROM staff_sessions s
		JOIN employees e ON e.id = s.employee_id WHERE s.token_hash = $1
		AND s.expires_at > now() AND e.active`, hash[:]).Scan(&employee.ID, &employee.Name, &employee.Role)
	if err != nil {
		return Employee{}, ErrCredentials
	}
	return employee, nil
}

func (s Store) Logout(ctx context.Context, token string) error {
	// Храним и ищем сессию по хешу токена.
	hash := sha256.Sum256([]byte(token))
	_, err := s.Pool.Exec(ctx, "DELETE FROM staff_sessions WHERE token_hash = $1", hash[:])
	return err
}
