// Запись сообщения заявителя в PostgreSQL.
package appeals

import (
	"context"
	"errors"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/identity"
	"github.com/jackc/pgx/v5"
)

func (store Store) SendMessage(ctx context.Context, number string, input MessageInput) (Message, error) {
	if err := input.Validate(); err != nil {
		return Message{}, err
	}
	hash, err := identity.HashTrackingNumber(number)
	if err != nil {
		return Message{}, ErrNotFound
	}
	id, err := identity.NewID()
	if err != nil {
		return Message{}, err
	}
	// Начинаем транзакцию для изменения счётчика и записи сообщения.
	tx, err := store.Pool.Begin(ctx)
	if err != nil {
		return Message{}, err
	}
	defer tx.Rollback(ctx)
	message := Message{ID: id, Text: input.Text, Author: "user", Kind: "message"}
	var appealID, status string
	// Атомарно увеличиваем счётчик сообщений обращения.
	err = tx.QueryRow(ctx, `UPDATE appeals SET last_message_sequence = last_message_sequence + 1
		WHERE tracking_hash = $1 RETURNING id, status, last_message_sequence`, hash[:]).Scan(
		&appealID, &status, &message.Sequence)
	if errors.Is(err, pgx.ErrNoRows) {
		return Message{}, ErrNotFound
	}
	if err != nil {
		return Message{}, err
	}
	// Запрещаем отправку в завершённое обращение.
	if status == "closed" {
		return Message{}, ErrClosed
	}
	// Сохраняем текст с полученным порядковым номером.
	err = tx.QueryRow(ctx, `INSERT INTO messages (id, appeal_id, author, body, sequence, created_at)
		VALUES ($1, $2, 'user', $3, $4, clock_timestamp()) RETURNING created_at`,
		id, appealID, input.Text, message.Sequence).Scan(&message.CreatedAt)
	if err != nil {
		return Message{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return Message{}, err
	}
	return message, nil
}
