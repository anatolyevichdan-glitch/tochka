// Чтение переписки специалистом с учётом назначения и участия в обращении.
package appeals

import "context"

func (store Store) ExpertHistory(ctx context.Context, appealID, employeeID string, after int64) (MessagePage, error) {
	if after < 0 {
		return MessagePage{}, ErrInvalid
	}
	rows, err := store.Pool.Query(ctx, `SELECT m.id,m.body,m.author,m.kind,m.created_at,m.sequence
		FROM messages m JOIN appeals a ON a.id=m.appeal_id WHERE a.id=$1 AND m.sequence>$3
		AND (a.expert_id=$2 OR EXISTS(SELECT 1 FROM appeal_colleagues c WHERE c.appeal_id=a.id AND c.employee_id=$2))
		ORDER BY m.sequence LIMIT 101`, appealID, employeeID, after)
	if err != nil {
		return MessagePage{}, err
	}
	defer rows.Close()
	page := MessagePage{Messages: make([]Message, 0), NextCursor: after}
	for rows.Next() {
		var m Message
		if err = rows.Scan(&m.ID, &m.Text, &m.Author, &m.Kind, &m.CreatedAt, &m.Sequence); err != nil {
			return MessagePage{}, err
		}
		page.Messages = append(page.Messages, m)
	}
	if rows.Err() != nil {
		return MessagePage{}, rows.Err()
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
