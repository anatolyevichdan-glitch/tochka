package main

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/appeals"
)

func TestStaffAssignmentAndTransfer(t *testing.T) {
	server, pool := testAPI(t)
	_, operator := testEmployee(t, pool, "operator")
	first, firstCookie := testEmployee(t, pool, "psychologist")
	second, secondCookie := testEmployee(t, pool, "lawyer")
	store := appeals.Store{Pool: pool}
	created, err := store.Create(context.Background(), appeals.Input{Category: "anxiety", Description: "Private synthetic workflow description"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Exec(context.Background(), "DELETE FROM appeals WHERE id=$1", created.Appeal.ID) })
	path := "/api/staff/appeals/" + created.Appeal.ID
	status, _ := staffRequest(t, server.URL, "PATCH", path+"/routing", fmt.Sprintf(`{"expertId":%q,"priority":"normal"}`, first.ID), operator)
	if status != 200 {
		t.Fatal("assignment failed")
	}
	status, _ = staffRequest(t, server.URL, "POST", path+"/messages", `{"text":"Synthetic expert answer"}`, firstCookie)
	if status != 201 {
		t.Fatal("assigned expert cannot reply")
	}
	status, _ = staffRequest(t, server.URL, "POST", path+"/messages", `{"text":"Unauthorized answer"}`, secondCookie)
	if status != 404 {
		t.Fatal("unassigned expert can reply")
	}
	status, body := staffRequest(t, server.URL, "POST", path+"/requests", fmt.Sprintf(`{"kind":"transfer","targetId":%q}`, second.ID), firstCookie)
	if status != 201 {
		t.Fatal("transfer request failed")
	}
	var request struct {
		ID string `json:"id"`
	}
	if err = json.Unmarshal([]byte(body), &request); err != nil {
		t.Fatal(err)
	}
	status, _ = staffRequest(t, server.URL, "PATCH", "/api/staff/requests/"+request.ID, `{"approve":true}`, operator)
	if status != 200 {
		t.Fatal("transfer approval failed")
	}
	status, _ = staffRequest(t, server.URL, "POST", path+"/messages", `{"text":"Former expert answer"}`, firstCookie)
	if status != 404 {
		t.Fatal("former expert retains write access")
	}
	status, _ = staffRequest(t, server.URL, "POST", path+"/messages", `{"text":"New expert recommendation","kind":"recommendation"}`, secondCookie)
	if status != 201 {
		t.Fatal("new expert cannot reply")
	}
	page, err := store.Messages(context.Background(), created.TrackingNumber, 0)
	if err != nil || len(page.Messages) != 2 || page.Messages[1].Kind != "recommendation" {
		t.Fatal("requester history is incorrect")
	}
	status, _ = staffRequest(t, server.URL, "PATCH", path+"/status", `{"status":"closed"}`, secondCookie)
	if status != 200 {
		t.Fatal("closure failed")
	}
	status, _ = staffRequest(t, server.URL, "POST", path+"/messages", `{"text":"Late answer"}`, secondCookie)
	if status != 409 {
		t.Fatal("closed appeal accepted a reply")
	}
}
