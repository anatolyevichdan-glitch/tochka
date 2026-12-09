package auth

import "testing"

func TestPasswordHash(t *testing.T) {
	const password = "synthetic-test-password"
	first, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	second, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if first == second || !CheckPassword(first, password) || CheckPassword(first, "incorrect") {
		t.Fatal("password hashes are not salted or verification failed")
	}
	for _, invalid := range []string{"", "plaintext", "pbkdf2-sha256$1$aa$bb"} {
		if CheckPassword(invalid, password) {
			t.Fatal("malformed hash accepted")
		}
	}
	if _, err = HashPassword("short"); err == nil {
		t.Fatal("short password accepted")
	}
}
