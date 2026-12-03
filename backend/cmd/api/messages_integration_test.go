package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/appeals"
)

func TestMessagesHTTP(t *testing.T) {
	server, pool := testAPI(t)
	store := appeals.Store{Pool: pool}
	create := func() appeals.Created {
		created, err := store.Create(context.Background(), appeals.Input{Category: "anxiety", Description: "Учебная переписка HTTP."})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { pool.Exec(context.Background(), "DELETE FROM appeals WHERE id = $1", created.Appeal.ID) })
		return created
	}
	owner, other := create(), create()
	client := &http.Client{Timeout: 5 * time.Second}
	request := func(method, path, number, body string, result any) int {
		req, err := http.NewRequest(method, server.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		if number != "" {
			req.Header.Set("Authorization", "Bearer "+number)
		}
		response, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if err = json.NewDecoder(response.Body).Decode(result); err != nil {
			t.Fatal(err)
		}
		if response.Header.Get("Cache-Control") != "no-store" {
			t.Fatal("chat response can be cached")
		}
		return response.StatusCode
	}
	const path = "/api/appeals/messages"
	var sent appeals.Message
	if request("POST", path, owner.TrackingNumber, `{"text":"Учебное сообщение"}`, &sent) != 201 || sent.Author != "user" || sent.Sequence != 1 {
		t.Fatal("message was not created")
	}
	var page appeals.MessagePage
	if request("GET", path, other.TrackingNumber, "", &page) != 200 || len(page.Messages) != 0 {
		t.Fatal("another appeal can see private messages")
	}
	var failure map[string]string
	for _, test := range []struct {
		method, query, number, body string
		status                      int
	}{
		{"GET", "", "", "", 401},
		{"GET", "?after=invalid", owner.TrackingNumber, "", 400},
		{"POST", "", owner.TrackingNumber, `{"text":"Text","author":"expert"}`, 400},
	} {
		if request(test.method, path+test.query, test.number, test.body, &failure) != test.status {
			t.Fatalf("unexpected status for %s %s", test.method, test.query)
		}
	}
	if _, err := pool.Exec(context.Background(), "UPDATE appeals SET status = 'closed', closed_at = now() WHERE id = $1", owner.Appeal.ID); err != nil {
		t.Fatal(err)
	}
	if request("POST", path, owner.TrackingNumber, `{"text":"Late"}`, &failure) != 409 {
		t.Fatal("closed appeal accepted a message")
	}
	if request("GET", path, owner.TrackingNumber, "", &page) != 200 || len(page.Messages) != 1 || page.Messages[0].ID != sent.ID {
		t.Fatal("closed appeal history was lost")
	}
}
