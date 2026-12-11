package appeals

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/database"
)

func TestEscalationSingleUse(t *testing.T) {
	url := os.Getenv("OTK_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("OTK_TEST_DATABASE_URL required")
	}
	ctx := context.Background()
	pool, err := database.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err = database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OTK_ESCALATION_KEY", strings.Repeat("cd", 32))
	store := Store{Pool: pool}
	created, err := store.Create(ctx, Input{Category: "safety", Description: "Synthetic crisis escalation test"})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Exec(ctx, "DELETE FROM appeals WHERE id=$1", created.Appeal.ID)
	if err = store.SaveContact(ctx, created.Appeal.ID, "synthetic-contact"); err != nil {
		t.Fatal(err)
	}
	var encrypted []byte
	if err = pool.QueryRow(ctx, "SELECT encrypted_contact FROM escalations WHERE appeal_id=$1", created.Appeal.ID).Scan(&encrypted); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encrypted), "synthetic-contact") {
		t.Fatal("plaintext contact persisted")
	}
	token, err := store.IssueEscalation(ctx, created.Appeal.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.IssueEscalation(ctx, created.Appeal.ID); err == nil {
		t.Fatal("active token overwritten")
	}
	var wg sync.WaitGroup
	success := make(chan string, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			value, err := store.RedeemEscalation(ctx, token)
			if err == nil {
				success <- value
			}
		}()
	}
	wg.Wait()
	close(success)
	count := 0
	for value := range success {
		count++
		if value != "synthetic-contact" {
			t.Fatal("incorrect contact")
		}
	}
	if count != 1 {
		t.Fatal("token was not redeemed exactly once")
	}
}
