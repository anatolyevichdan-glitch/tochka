package main

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/appeals"
)

func TestStaffPrivacy(t *testing.T) {
	server, pool := testAPI(t)
	_, operator := testEmployee(t, pool, "operator")
	_, admin := testEmployee(t, pool, "admin")
	_, analyst := testEmployee(t, pool, "analyst")
	created, err := (appeals.Store{Pool: pool}).Create(context.Background(), appeals.Input{Category: "family", Description: "private description must not reach staff queue"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Exec(context.Background(), "DELETE FROM appeals WHERE id=$1", created.Appeal.ID) })
	status, body := staffRequest(t, server.URL, "GET", "/api/staff/appeals", "", operator)
	if status != 200 || strings.Contains(body, "private description") || strings.Contains(body, "description") {
		t.Fatal("operator queue leaks content")
	}
	for _, cookie := range []*http.Cookie{operator, admin, analyst} {
		status, _ = staffRequest(t, server.URL, "GET", "/api/staff/appeals/"+created.Appeal.ID+"/messages", "", cookie)
		if status != 403 {
			t.Fatal("non-expert accessed messages")
		}
	}
	status, _ = staffRequest(t, server.URL, "GET", "/api/staff/statistics", "", analyst)
	if status != 200 {
		t.Fatal("analyst cannot view aggregate statistics")
	}
	status, _ = staffRequest(t, server.URL, "GET", "/api/staff/employees", "", analyst)
	if status != 403 {
		t.Fatal("analyst can manage employees")
	}
	status, _ = staffRequest(t, server.URL, "GET", "/api/staff/appeals", "", nil)
	if status != 401 {
		t.Fatal("unauthenticated access accepted")
	}
}
