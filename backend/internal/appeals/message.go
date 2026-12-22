// Модель сообщения и проверка входного текста перед сохранением.
package appeals

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

var ErrClosed = errors.New("appeal is closed")

type MessageInput struct {
	Text string `json:"text"`
}

func (input *MessageInput) Validate() error {
	input.Text = strings.TrimSpace(input.Text)
	length := utf8.RuneCountInString(input.Text)
	if length < 1 || length > 2500 || !utf8.ValidString(input.Text) || strings.ContainsRune(input.Text, 0) {
		return ErrInvalid
	}
	return nil
}

type Message struct {
	ID        string    `json:"id"`
	Text      string    `json:"text"`
	Author    string    `json:"author"`
	Kind      string    `json:"kind"`
	CreatedAt time.Time `json:"createdAt"`
	Sequence  int64     `json:"sequence,string"`
}
