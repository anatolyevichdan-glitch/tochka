// Регистрация WebSocket-маршрутов и открытие соединения для передачи переписки.
package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/appeals"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func registerWebSocket(mux *http.ServeMux, store appeals.Store) {
	connections := make(chan struct{}, 128)
	handler := func(w http.ResponseWriter, r *http.Request) {
		select {
		case connections <- struct{}{}:
			defer func() { <-connections }()
		default:
			fail(w, 503, "Слишком много соединений")
			return
		}
		connection, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer connection.CloseNow()
		connection.SetReadLimit(4096)
		var input websocketInput
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		err = wsjson.Read(ctx, connection, &input)
		cancel()
		if err != nil || input.After < 0 {
			connection.Close(websocket.StatusPolicyViolation, "Invalid authentication")
			return
		}
		lifetime, stop := context.WithTimeout(r.Context(), 5*time.Minute)
		defer stop()
		lifetime = connection.CloseRead(lifetime)
		streamChat(lifetime, connection, r, store, input)
	}
	mux.HandleFunc("GET /api/appeals/ws", handler)
	mux.HandleFunc("GET /api/staff/appeals/{id}/ws", handler)
}
