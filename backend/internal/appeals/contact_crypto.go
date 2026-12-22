// Шифрование добровольно предоставленного контакта алгоритмом AES-256-GCM.
package appeals

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
)

func contactCipher() (cipher.AEAD, error) {
	// Получаем 32-байтовый ключ из переменной окружения.
	key, err := hex.DecodeString(os.Getenv("OTK_ESCALATION_KEY"))
	if err != nil || len(key) != 32 {
		return nil, errors.New("OTK_ESCALATION_KEY must be 32 bytes in hexadecimal")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func encryptContact(appealID, contact string) ([]byte, error) {
	c, err := contactCipher()
	if err != nil {
		return nil, err
	}
	// Для каждой операции шифрования создаём новый случайный nonce.
	nonce := make([]byte, c.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return nil, err
	}
	// Шифруем контакт и связываем его с идентификатором обращения.
	return c.Seal(nonce, nonce, []byte(contact), []byte(appealID)), nil
}

func decryptContact(appealID string, data []byte) (string, error) {
	c, err := contactCipher()
	if err != nil {
		return "", err
	}
	if len(data) < c.NonceSize() {
		return "", ErrInvalid
	}
	plain, err := c.Open(nil, data[:c.NonceSize()], data[c.NonceSize():], []byte(appealID))
	return string(plain), err
}
