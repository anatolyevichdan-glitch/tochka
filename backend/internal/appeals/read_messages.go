// Чтение переписки порциями по курсору sequence.
package appeals

import "context"

type MessagePage struct {
	Messages   []Message `json:"messages"`
	NextCursor int64     `json:"nextCursor,string"`
	HasMore    bool      `json:"hasMore"`
}

func (store Store) Messages(ctx context.Context, number string, after int64) (MessagePage, error) {
	if after < 0 {
		return MessagePage{}, ErrInvalid
	}
	appeal, err := store.ByTracking(ctx, number)
	if err != nil {
		return MessagePage{}, err
	}
	// Получаем до 101 записи: дополнительная запись показывает, есть ли следующая страница.
	rows, err := store.Pool.Query(ctx, `SELECT id, body, author, kind, created_at, sequence
		FROM messages WHERE appeal_id = $1 AND sequence > $2 ORDER BY sequence LIMIT 101`, appeal.ID, after)
	if err != nil {
		return MessagePage{}, err
	}
	defer rows.Close()
	page := MessagePage{Messages: make([]Message, 0), NextCursor: after}
	for rows.Next() {
		var message Message
		if err = rows.Scan(&message.ID, &message.Text, &message.Author, &message.Kind, &message.CreatedAt, &message.Sequence); err != nil {
			return MessagePage{}, err
		}
		page.Messages = append(page.Messages, message)
	}
	if err = rows.Err(); err != nil {
		return MessagePage{}, err
	}
	if len(page.Messages) > 100 {
		page.HasMore = true
		page.Messages = page.Messages[:100]
	}
	if len(page.Messages) > 0 {
		page.NextCursor = page.Messages[len(page.Messages)-1].Sequence
	}
	return page, nil
}
