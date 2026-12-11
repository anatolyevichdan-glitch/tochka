package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/auth"
	"github.com/anatolyevichdan-glitch/tochka/backend/internal/identity"
)

func TestStaffSession(t *testing.T) {
	server, pool := testAPI(t)
	id, err := identity.NewID()
	if err != nil {
		t.Fatal(err)
	}
	hash, err := auth.HashPassword("synthetic-password-123")
	if err != nil {
		t.Fatal(err)
	}
	username := "test-" + id
	_, err = pool.Exec(context.Background(), `INSERT INTO employees (id, username, display_name, role, password_hash)
		VALUES ($1, $2, 'Test operator', 'operator', $3)`, id, username, hash)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Exec(context.Background(), "DELETE FROM employees WHERE id = $1", id) })
	request := func(method, path, password string, cookie *http.Cookie) *http.Response {
		t.Helper()
		body, _ := json.Marshal(map[string]string{"username": username, "password": password})
		req, err := http.NewRequest(method, server.URL+path, strings.NewReader(string(body)))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Otklik-Request", "1")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		response, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { response.Body.Close() })
		return response
	}
	if response := request("POST", "/api/staff/login", "incorrect", nil); response.StatusCode != 401 {
		t.Fatal("wrong password accepted")
	}
	response := request("POST", "/api/staff/login", "synthetic-password-123", nil)
	if response.StatusCode != 200 || len(response.Cookies()) != 1 {
		t.Fatal("login failed")
	}
	cookie := response.Cookies()[0]
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode {
		t.Fatal("unsafe cookie")
	}
	if request("GET", "/api/staff/me", "", cookie).StatusCode != 200 {
		t.Fatal("session not authenticated")
	}
	if request("POST", "/api/staff/logout", "", cookie).StatusCode != 200 {
		t.Fatal("logout failed")
	}
	if request("GET", "/api/staff/me", "", cookie).StatusCode != 401 {
		t.Fatal("revoked session accepted")
	}
}
