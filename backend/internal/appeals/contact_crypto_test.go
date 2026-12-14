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

func TestContactRejectsInvalidKey(t *testing.T) {
	for _, key := range []string{"", "not-hex", strings.Repeat("ab", 31), strings.Repeat("ab", 33)} {
		t.Setenv("OTK_ESCALATION_KEY", key)
		if _, err := encryptContact("appeal-a", "synthetic contact"); err == nil {
			t.Error("encryption accepted invalid key")
		}
		if plain, err := decryptContact("appeal-a", make([]byte, 32)); err == nil || plain != "" {
			t.Error("decryption accepted invalid key or returned plaintext")
		}
	}
}

func TestContactRejectsTruncatedCiphertext(t *testing.T) {
	t.Setenv("OTK_ESCALATION_KEY", strings.Repeat("ab", 32))
	data, err := encryptContact("appeal-a", "synthetic contact")
	if err != nil {
		t.Fatal(err)
	}
	for length := 0; length < len(data); length++ {
		if plain, err := decryptContact("appeal-a", data[:length]); err == nil || plain != "" {
			t.Errorf("accepted ciphertext truncated to %d bytes", length)
		}
	}
}
