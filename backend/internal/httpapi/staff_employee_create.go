// Создание учётной записи сотрудника администратором.
package httpapi

import (
	"github.com/anatolyevichdan-glitch/tochka/backend/internal/auth"
	"github.com/anatolyevichdan-glitch/tochka/backend/internal/identity"
	"net/http"
)

type employeeInput struct {
	Username string `json:"username"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	Password string `json:"password"`
	Active   bool   `json:"active"`
}

func createEmployee(w http.ResponseWriter, r *http.Request, store auth.Store, input employeeInput) {
	hash, err := auth.HashPassword(input.Password)
	if err != nil {
		fail(w, 400, "Пароль должен содержать от 12 до 256 байт")
		return
	}
	id, err := identity.NewID()
	if err != nil {
		fail(w, 503, "Создание недоступно")
		return
	}
	_, err = store.Pool.Exec(r.Context(), `INSERT INTO employees(id,username,display_name,role,password_hash,active) VALUES($1,$2,$3,$4,$5,$6)`, id, input.Username, input.Name, input.Role, hash, input.Active)
	if err != nil {
		fail(w, 409, "Не удалось создать сотрудника. Проверьте уникальность логина.")
		return
	}
	writeJSON(w, 201, map[string]string{"id": id})
	return
}
