// Передача новых сообщений через WebSocket.
package httpapi

import (
	"context"
	"github.com/anatolyevichdan-glitch/tochka/backend/internal/appeals"
	"github.com/anatolyevichdan-glitch/tochka/backend/internal/auth"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"net/http"
	"time"
)

type websocketInput struct {
	Number string `json:"number"`
	After  int64  `json:"after,string"`
}

func streamChat(lifetime context.Context, connection *websocket.Conn, r *http.Request, store appeals.Store, input websocketInput) {
	var err error
	// Раз в секунду проверяем появление новых сообщений.
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		ctx, cancel := context.WithTimeout(lifetime, 5*time.Second)
		var page appeals.MessagePage
		if id := r.PathValue("id"); id != "" {
			cookie, cookieErr := r.Cookie(sessionCookie)
			if cookieErr != nil {
				cancel()
				return
			}
			// Повторно проверяем сессию сотрудника при чтении истории.
			e, authErr := (auth.Store{Pool: store.Pool}).Authenticate(ctx, cookie.Value)
			if authErr != nil || !expertRole(e.Role) {
				cancel()
				return
			}
			page, err = store.ExpertHistory(ctx, id, e.ID, input.After)
		} else {
			page, err = store.Messages(ctx, input.Number, input.After)
		}
		if err != nil {
			cancel()
			connection.Close(websocket.StatusPolicyViolation, "Appeal unavailable")
			return
		}
		if len(page.Messages) > 0 {
			// Отправляем новые сообщения клиенту в JSON.
			err = wsjson.Write(ctx, connection, page)
		}
		cancel()
		if err != nil {
			return
		}
		// Обновляем курсор после полученной страницы.
		input.After = page.NextCursor
		if page.HasMore {
			continue
		}
		select {
		case <-lifetime.Done():
			return
		case <-ticker.C:
		}
	}
}
