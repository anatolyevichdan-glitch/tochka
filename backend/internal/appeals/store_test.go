package appeals

import (
	"bytes"
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/database"
	"github.com/anatolyevichdan-glitch/tochka/backend/internal/identity"
)

func TestStore(t *testing.T) {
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
	defer pool.Close()
	if err = database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	store := Store{Pool: pool}
	created, err := store.Create(ctx, Input{Category: "safety", Description: "Учебная проверка сохранения."})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Exec(context.Background(), "DELETE FROM appeals WHERE id = $1", created.Appeal.ID)
	found, err := store.ByTracking(ctx, created.TrackingNumber)
	if err != nil || found != created.Appeal || found.Priority != "urgent" {
		t.Fatalf("appeal lookup failed: %v", err)
	}
	expected, err := identity.HashTrackingNumber(created.TrackingNumber)
	if err != nil {
		t.Fatal(err)
	}
	var stored []byte
	if err = pool.QueryRow(ctx, "SELECT tracking_hash FROM appeals WHERE id = $1", found.ID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(stored, expected[:]) {
		t.Fatal("tracking number was not stored as a SHA-256 digest")
	}
	if _, err = store.ByTracking(ctx, "invalid"); !errors.Is(err, ErrNotFound) {
		t.Fatal("invalid tracking number was accepted")
	}
}
