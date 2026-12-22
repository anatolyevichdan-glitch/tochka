// Сохранение сообщения или рекомендации специалиста после проверки доступа.
package appeals

import (
	"context"
	"errors"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/identity"
	"github.com/jackc/pgx/v5"
)

func (store Store) ExpertMessage(ctx context.Context, appealID, employeeID, kind string, input MessageInput) (Message, error) {
	if err := input.Validate(); err != nil {
		return Message{}, err
	}
	if kind != "message" && kind != "recommendation" {
		return Message{}, ErrInvalid
	}
	tx, err := store.Pool.Begin(ctx)
	if err != nil {
		return Message{}, err
	}
	defer tx.Rollback(ctx)
	var status string
	var sequence int64
	err = tx.QueryRow(ctx, `SELECT status,last_message_sequence FROM appeals a WHERE id=$1
		AND (expert_id=$2 OR EXISTS(SELECT 1 FROM appeal_colleagues c WHERE c.appeal_id=a.id AND c.employee_id=$2))
		FOR UPDATE`, appealID, employeeID).Scan(&status, &sequence)
	if errors.Is(err, pgx.ErrNoRows) {
		return Message{}, ErrNotFound
	}
	if err != nil {
		return Message{}, err
	}
	if status == "closed" {
		return Message{}, ErrClosed
	}
	id, err := identity.NewID()
	if err != nil {
		return Message{}, err
	}
	message := Message{ID: id, Text: input.Text, Author: "expert", Kind: kind, Sequence: sequence + 1}
	_, err = tx.Exec(ctx, `UPDATE appeals SET last_message_sequence=$2 WHERE id=$1`, appealID, message.Sequence)
	if err != nil {
		return Message{}, err
	}
	err = tx.QueryRow(ctx, `INSERT INTO messages(id,appeal_id,employee_id,author,kind,body,sequence,created_at)
		VALUES($1,$2,$3,'expert',$4,$5,$6,clock_timestamp()) RETURNING created_at`, id, appealID, employeeID, kind, input.Text, message.Sequence).Scan(&message.CreatedAt)
	if err != nil {
		return Message{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return Message{}, err
	}
	return message, nil
}
