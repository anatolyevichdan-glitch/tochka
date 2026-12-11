package main

import (
	"context"
	"testing"
)

func TestDisabledEmployeeSession(t *testing.T) {
	server, pool := testAPI(t)
	employee, cookie := testEmployee(t, pool, "operator")
	if status, _ := staffRequest(t, server.URL, "GET", "/api/staff/me", "", cookie); status != 200 {
		t.Fatal("session not accepted")
	}
	if _, err := pool.Exec(context.Background(), "UPDATE employees SET active=false WHERE id=$1", employee.ID); err != nil {
		t.Fatal(err)
	}
	if status, _ := staffRequest(t, server.URL, "GET", "/api/staff/me", "", cookie); status != 401 {
		t.Fatal("disabled account retains access")
	}
}

func TestExpiredEmployeeSession(t *testing.T) {
	server, pool := testAPI(t)
	employee, cookie := testEmployee(t, pool, "psychologist")
	if _, err := pool.Exec(context.Background(), "UPDATE staff_sessions SET expires_at=now()-interval '1 second' WHERE employee_id=$1", employee.ID); err != nil {
		t.Fatal(err)
	}
	if status, _ := staffRequest(t, server.URL, "GET", "/api/staff/me", "", cookie); status != 401 {
		t.Fatal("expired session accepted")
	}
}
