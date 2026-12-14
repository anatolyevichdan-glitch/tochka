package auth

import (
	"strings"
	"testing"
)

func TestPasswordByteBoundaries(t *testing.T) {
	for _, password := range []string{strings.Repeat("a", 11), strings.Repeat("a", 257), strings.Repeat("я", 129)} {
		if _, err := HashPassword(password); err == nil {
			t.Errorf("accepted password of %d bytes", len(password))
		}
	}
	for _, password := range []string{strings.Repeat("я", 6), strings.Repeat("a", 256)} {
		hash, err := HashPassword(password)
		if err != nil {
			t.Fatal(err)
		}
		if !CheckPassword(hash, password) {
			t.Errorf("cannot verify password of %d bytes", len(password))
		}
		if CheckPassword(hash, strings.Repeat("a", 257)) {
			t.Error("accepted oversized password")
		}
	}
}

func TestMalformedPasswordHash(t *testing.T) {
	salt, key := strings.Repeat("ab", 16), strings.Repeat("cd", 32)
	for name, encoded := range map[string]string{
		"algorithm":     "sha256$600000$" + salt + "$" + key,
		"iterations":    "pbkdf2-sha256$0$" + salt + "$" + key,
		"salt encoding": "pbkdf2-sha256$600000$zz$" + key,
		"salt length":   "pbkdf2-sha256$600000$ab$" + key,
		"key encoding":  "pbkdf2-sha256$600000$" + salt + "$zz",
		"key length":    "pbkdf2-sha256$600000$" + salt + "$cd",
		"extra field":   "pbkdf2-sha256$600000$" + salt + "$" + key + "$extra",
	} {
		t.Run(name, func(t *testing.T) {
			if CheckPassword(encoded, "synthetic-password") {
				t.Error("malformed hash accepted")
			}
		})
	}
}
