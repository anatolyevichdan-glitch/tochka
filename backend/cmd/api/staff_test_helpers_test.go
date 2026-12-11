package main

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/auth"
	"github.com/anatolyevichdan-glitch/tochka/backend/internal/identity"
	"github.com/jackc/pgx/v5/pgxpool"
)

func testEmployee(t *testing.T, pool *pgxpool.Pool, role string) (auth.Employee, *http.Cookie) {
	t.Helper()
	id, err := identity.NewID()
	if err != nil {
		t.Fatal(err)
	}
	hash, err := auth.HashPassword("test-password-for-roles")
	if err != nil {
		t.Fatal(err)
	}
	_, err = pool.Exec(context.Background(), `INSERT INTO employees(id,username,display_name,role,password_hash) VALUES($1,$2,'Test employee',$3,$4)`, id, id, role, hash)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Exec(context.Background(), "DELETE FROM employees WHERE id=$1", id) })
	employee, token, err := (auth.Store{Pool: pool}).Login(context.Background(), id, "test-password-for-roles")
	if err != nil {
		t.Fatal(err)
	}
	return employee, &http.Cookie{Name: "otklik_staff", Value: token}
}

func staffRequest(t *testing.T, base, method, path, body string, cookie *http.Cookie) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, base+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Otklik-Request", "1")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.Header.Get("Cache-Control") != "no-store" {
		t.Fatal("private response can be cached")
	}
	return response.StatusCode, string(data)
}
