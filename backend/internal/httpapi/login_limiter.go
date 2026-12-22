// Ограничение частоты попыток входа для уменьшения нагрузки при проверке паролей.
package httpapi

import (
	"sync"
	"time"
)

type loginLimiter struct {
	mu    sync.Mutex
	start time.Time
	count int
}

func (l *loginLimiter) allow(now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if now.Sub(l.start) >= time.Minute {
		l.start = now
		l.count = 0
	}
	if l.count >= 30 {
		return false
	}
	l.count++
	return true
}
