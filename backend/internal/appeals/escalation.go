// Сохранение зашифрованного контакта и выпуск одноразового токена на 15 минут.
package appeals

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

func (store Store) SaveContact(ctx context.Context, appealID, contact string) error {
	contact = strings.TrimSpace(contact)
	if len(contact) < 3 || len(contact) > 1000 {
		return ErrInvalid
	}
	// Шифруем контакт до записи в базу.
	data, err := encryptContact(appealID, contact)
	if err != nil {
		return err
	}
	result, err := store.Pool.Exec(ctx, `INSERT INTO escalations(appeal_id,encrypted_contact)
		SELECT id,$2 FROM appeals WHERE id=$1 AND status<>'closed'
		ON CONFLICT(appeal_id) DO UPDATE SET encrypted_contact=EXCLUDED.encrypted_contact
		WHERE escalations.token_hash IS NULL AND NOT escalations.used`, appealID, data)
	if err != nil {
		return err
	}
	if result.RowsAffected() != 1 {
		return ErrClosed
	}
	return nil
}

func (store Store) IssueEscalation(ctx context.Context, appealID string) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := hex.EncodeToString(raw)
	// В БД используется хеш секретного токена.
	hash := sha256.Sum256([]byte(token))
	result, err := store.Pool.Exec(ctx, `UPDATE escalations e SET token_hash=$2,expires_at=now()+interval '15 minutes'
		FROM appeals a WHERE e.appeal_id=a.id AND a.id=$1 AND a.priority='urgent' AND a.status<>'closed'
		AND NOT e.used AND (e.token_hash IS NULL OR e.expires_at<now())`, appealID, hash[:])
	if err != nil {
		return "", err
	}
	if result.RowsAffected() != 1 {
		return "", ErrNotFound
	}
	return token, nil
}

func (store Store) RedeemEscalation(ctx context.Context, token string) (string, error) {
	if len(token) != 64 {
		return "", ErrInvalid
	}
	// В БД используется хеш секретного токена.
	hash := sha256.Sum256([]byte(token))
	// Использование токена и получение контакта выполняются атомарно.
	tx, err := store.Pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	var id string
	var encrypted []byte
	err = tx.QueryRow(ctx, `UPDATE escalations SET used=true WHERE token_hash=$1 AND NOT used AND expires_at>now() RETURNING appeal_id,encrypted_contact`, hash[:]).Scan(&id, &encrypted)
	if err != nil {
		return "", ErrNotFound
	}
	contact, err := decryptContact(id, encrypted)
	if err != nil {
		return "", err
	}
	if err = tx.Commit(ctx); err != nil {
		return "", err
	}
	return contact, nil
}
