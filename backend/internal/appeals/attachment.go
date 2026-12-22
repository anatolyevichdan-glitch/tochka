// Хранение вложений в PostgreSQL.
package appeals

import (
	"context"
	"errors"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/identity"
	"github.com/jackc/pgx/v5"
)

type Attachment struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
	Size int    `json:"size"`
}

func (store Store) Upload(ctx context.Context, appealID, name, media string, data []byte) (Attachment, error) {
	if len(data) < 1 || len(data) > 10485760 {
		return Attachment{}, ErrInvalid
	}
	// Метаданные и содержимое должны сохраняться вместе.
	tx, err := store.Pool.Begin(ctx)
	if err != nil {
		return Attachment{}, err
	}
	defer tx.Rollback(ctx)
	var status string
	// Блокируем обращение на время проверки и загрузки.
	err = tx.QueryRow(ctx, `SELECT status FROM appeals WHERE id=$1 FOR UPDATE`, appealID).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return Attachment{}, ErrNotFound
	}
	if err != nil {
		return Attachment{}, err
	}
	if status == "closed" {
		return Attachment{}, ErrClosed
	}
	var count int
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM attachments WHERE appeal_id=$1`, appealID).Scan(&count); err != nil {
		return Attachment{}, err
	}
	// Ограничиваем число файлов на одно обращение.
	if count >= 5 {
		return Attachment{}, ErrInvalid
	}
	id, err := identity.NewID()
	if err != nil {
		return Attachment{}, err
	}
	// Сохраняем имя, тип, размер и связь с обращением.
	_, err = tx.Exec(ctx, `INSERT INTO attachments(id,appeal_id,original_name,media_type,size_bytes,storage_key) VALUES($1,$2,$3,$4,$5,$6)`, id, appealID, name, media, len(data), id)
	if err != nil {
		return Attachment{}, err
	}
	// Записываем двоичное содержимое в BYTEA.
	_, err = tx.Exec(ctx, `INSERT INTO attachment_content(attachment_id,content) VALUES($1,$2)`, id, data)
	if err != nil {
		return Attachment{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return Attachment{}, err
	}
	return Attachment{ID: id, Name: name, Type: media, Size: len(data)}, nil
}
