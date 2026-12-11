package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/appeals"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func TestWebSocketPrivateHistory(t *testing.T) {
	server, pool := testAPI(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	store := appeals.Store{Pool: pool}
	created, err := store.Create(ctx, appeals.Input{Category: "other", Description: "Synthetic WebSocket test"})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Exec(context.Background(), "DELETE FROM appeals WHERE id=$1", created.Appeal.ID)
	want, err := store.SendMessage(ctx, created.TrackingNumber, appeals.MessageInput{Text: "Private WebSocket message"})
	if err != nil {
		t.Fatal(err)
	}
	connection, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+"/api/appeals/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.CloseNow()
	if err = wsjson.Write(ctx, connection, map[string]string{"number": created.TrackingNumber, "after": "0"}); err != nil {
		t.Fatal(err)
	}
	var page appeals.MessagePage
	if err = wsjson.Read(ctx, connection, &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Messages) != 1 || page.Messages[0].ID != want.ID {
		t.Fatal("wrong history delivered")
	}
	other, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+"/api/appeals/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer other.CloseNow()
	if err = wsjson.Write(ctx, other, map[string]string{"number": "invalid", "after": "0"}); err != nil {
		t.Fatal(err)
	}
	if err = wsjson.Read(ctx, other, &page); err == nil {
		t.Fatal("unknown secret received private history")
	}
}
