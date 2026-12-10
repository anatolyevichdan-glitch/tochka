package appeals

import (
	"strings"
	"testing"
)

func TestContactEncryption(t *testing.T) {
	t.Setenv("OTK_ESCALATION_KEY", strings.Repeat("ab", 32))
	data, err := encryptContact("appeal-a", "synthetic contact")
	if err != nil {
		t.Fatal(err)
	}
	other, err := encryptContact("appeal-a", "synthetic contact")
	if err != nil {
		t.Fatal(err)
	}
	if string(data) == string(other) || strings.Contains(string(data), "synthetic") {
		t.Fatal("encryption nonce is reused or plaintext stored")
	}
	plain, err := decryptContact("appeal-a", data)
	if err != nil || plain != "synthetic contact" {
		t.Fatal("decryption failed")
	}
	if _, err = decryptContact("appeal-b", data); err == nil {
		t.Fatal("ciphertext can be moved to another appeal")
	}
	data[len(data)-1] ^= 1
	if _, err = decryptContact("appeal-a", data); err == nil {
		t.Fatal("modified ciphertext accepted")
	}
}
