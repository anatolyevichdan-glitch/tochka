// Структуры обращения и проверка категории, описания и кодировки.
package appeals

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

var ErrInvalid = errors.New("invalid appeal")

type Input struct {
	Category         string `json:"category"`
	Description      string `json:"description"`
	PreviousTracking string `json:"previousTracking,omitempty"`
}

// Проверяем данные на сервере независимо от интерфейса.
func (input *Input) Validate() error {
	input.Description = strings.TrimSpace(input.Description)
	length := utf8.RuneCountInString(input.Description)
	if length < 10 || length > 2500 || !utf8.ValidString(input.Description) ||
		strings.ContainsRune(input.Description, 0) {
		return ErrInvalid
	}
	switch input.Category {
	case "anxiety", "conflict", "bullying", "family", "safety", "other":
		return nil
	default:
		return ErrInvalid
	}
}

type Appeal struct {
	ID          string    `json:"id"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	Priority    string    `json:"priority"`
	CreatedAt   time.Time `json:"createdAt"`
}
