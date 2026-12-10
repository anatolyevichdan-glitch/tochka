package httpapi

import (
	"testing"
	"time"
)

func TestLoginLimiter(t *testing.T) {
	l := loginLimiter{}
	now := time.Now()
	for i := 0; i < 30; i++ {
		if !l.allow(now) {
			t.Fatal("valid attempt rejected")
		}
	}
	if l.allow(now.Add(59 * time.Second)) {
		t.Fatal("login limit not enforced")
	}
	if !l.allow(now.Add(time.Minute)) {
		t.Fatal("login budget not renewed")
	}
}
