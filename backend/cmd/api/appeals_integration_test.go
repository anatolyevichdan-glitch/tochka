package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/appeals"
	"github.com/anatolyevichdan-glitch/tochka/backend/internal/database"
	"github.com/jackc/pgx/v5/pgxpool"
)

func testAPI(t *testing.T) (*httptest.Server, *pgxpool.Pool) {
	t.Helper()
	url := os.Getenv("OTK_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("OTK_TEST_DATABASE_URL is required for database integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := database.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err = database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(routes(pool))
	t.Cleanup(server.Close)
	return server, pool
}

func TestAppealHTTP(t *testing.T) {
	server, pool := testAPI(t)
	client := &http.Client{Timeout: 5 * time.Second}
	post := func(path, body string, result any) int {
		response, err := client.Post(server.URL+path, "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if err = json.NewDecoder(response.Body).Decode(result); err != nil {
			t.Fatal(err)
		}
		if response.Header.Get("Cache-Control") != "no-store" {
			t.Fatal("private response can be cached")
		}
		return response.StatusCode
	}
	var created appeals.Created
	if post("/api/appeals", `{"category":"anxiety","description":"Учебный HTTP-запрос."}`, &created) != 201 {
		t.Fatal("appeal creation failed")
	}
	defer pool.Exec(context.Background(), "DELETE FROM appeals WHERE id = $1", created.Appeal.ID)
	query, err := json.Marshal(map[string]string{"trackingNumber": created.TrackingNumber})
	if err != nil {
		t.Fatal(err)
	}
	// Проверяем, что новое обращение видно оператору, но не постороннему специалисту.
	_, operator := testEmployee(t, pool, "operator")
	_, expert := testEmployee(t, pool, "psychologist")
	status, body := staffRequest(t, server.URL, "GET", "/api/staff/appeals", "", operator)
	if status != 200 || !strings.Contains(body, created.Appeal.ID) || strings.Contains(body, created.Appeal.Description) {
		t.Fatal("new appeal missing from operator queue or private description leaked")
	}
	status, body = staffRequest(t, server.URL, "GET", "/api/staff/appeals", "", expert)
	if status != 200 || strings.Contains(body, created.Appeal.ID) {
		t.Fatal("unassigned expert can see new appeal")
	}
	var found appeals.Appeal
	if post("/api/appeals/check", string(query), &found) != 200 || found.ID != created.Appeal.ID {
		t.Fatal("created appeal cannot be found")
	}
	var failure map[string]string
	if post("/api/appeals", `{"category":"unknown","description":"Учебный HTTP-запрос."}`, &failure) != 400 {
		t.Fatal("invalid category accepted")
	}
	if post("/api/appeals/check", `{"trackingNumber":"unknown"}`, &failure) != 404 {
		t.Fatal("unknown tracking number accepted")
	}
}
