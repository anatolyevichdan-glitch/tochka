package appeals

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/database"
)

func TestMessageStore(t *testing.T) {
	url := os.Getenv("OTK_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("OTK_TEST_DATABASE_URL is required for database integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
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
	created, err := store.Create(ctx, Input{Category: "anxiety", Description: "Учебная переписка."})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Exec(context.Background(), "DELETE FROM appeals WHERE id = $1", created.Appeal.ID)
	first, err := store.SendMessage(ctx, created.TrackingNumber, MessageInput{Text: "First"})
	if err != nil || first.Sequence != 1 {
		t.Fatalf("first message failed: %v", err)
	}
	if _, err = pool.Exec(ctx, "DELETE FROM messages WHERE id = $1", first.ID); err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 8)
	for range 8 {
		go func() {
			_, err := store.SendMessage(ctx, created.TrackingNumber, MessageInput{Text: "Concurrent message"})
			results <- err
		}()
	}
	for range 8 {
		if err = <-results; err != nil {
			t.Fatal(err)
		}
	}
	for range 96 {
		if _, err = store.SendMessage(ctx, created.TrackingNumber, MessageInput{Text: "Учебное сообщение"}); err != nil {
			t.Fatal(err)
		}
	}
	page, err := store.Messages(ctx, created.TrackingNumber, 0)
	if err != nil || len(page.Messages) != 100 || !page.HasMore || page.Messages[0].Sequence != 2 {
		t.Fatalf("first page failed: %v", err)
	}
	tail, err := store.Messages(ctx, created.TrackingNumber, page.NextCursor)
	if err != nil || len(tail.Messages) != 4 || tail.HasMore || tail.NextCursor != 105 {
		t.Fatalf("continuation page failed: %v", err)
	}
	if _, err = store.Messages(ctx, created.TrackingNumber, -1); !errors.Is(err, ErrInvalid) {
		t.Fatal("negative cursor accepted")
	}
	if _, err = pool.Exec(ctx, "UPDATE appeals SET status = 'closed', closed_at = now() WHERE id = $1", created.Appeal.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = store.SendMessage(ctx, created.TrackingNumber, MessageInput{Text: "Late"}); !errors.Is(err, ErrClosed) {
		t.Fatal("closed appeal accepted a message")
	}
	var counter int64
	if err = pool.QueryRow(ctx, "SELECT last_message_sequence FROM appeals WHERE id = $1", created.Appeal.ID).Scan(&counter); err != nil || counter != 105 {
		t.Fatal("rejected message changed the counter")
	}
}
