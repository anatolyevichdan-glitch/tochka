package main

import (
	"context"
	"sync"
	"testing"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/appeals"
)

func TestConcurrentAttachmentLimit(t *testing.T) {
	_, pool := testAPI(t)
	ctx := context.Background()
	store := appeals.Store{Pool: pool}
	created, err := store.Create(ctx, appeals.Input{Category: "other", Description: "Synthetic concurrent attachment test"})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Exec(ctx, "DELETE FROM appeals WHERE id=$1", created.Appeal.ID)
	var wg sync.WaitGroup
	results := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := store.Upload(ctx, created.Appeal.ID, "test.pdf", "application/pdf", []byte("%PDF synthetic"))
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	saved := 0
	for err := range results {
		if err == nil {
			saved++
		} else if err != appeals.ErrInvalid {
			t.Fatal(err)
		}
	}
	if saved != 5 {
		t.Fatalf("saved %d attachments, want 5", saved)
	}
	var complete int
	err = pool.QueryRow(ctx, `SELECT count(*) FROM attachments a JOIN attachment_content c ON c.attachment_id=a.id WHERE a.appeal_id=$1`, created.Appeal.ID).Scan(&complete)
	if err != nil || complete != 5 {
		t.Fatal("metadata and content are inconsistent")
	}
}
