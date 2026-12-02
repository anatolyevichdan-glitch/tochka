package database

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestLegacyMessageSequence(t *testing.T) {
	url := os.Getenv("OTK_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("OTK_TEST_DATABASE_URL is required for database integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	schema := pgx.Identifier{"test_" + rand.Text()}.Sanitize()
	if _, err = pool.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer pool.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
	config := pool.Config()
	config.ConnConfig.RuntimeParams["search_path"] = schema
	isolated, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer isolated.Close()
	script, err := migrations.ReadFile("migrations/001_initial.sql")
	if err != nil {
		t.Fatal(err)
	}
	script = bytes.ReplaceAll(script, []byte("\r\n"), []byte("\n"))
	checksum := sha256.Sum256(script)
	_, err = isolated.Exec(ctx, string(script)+`
		CREATE TABLE schema_migrations (name text PRIMARY KEY, checksum bytea NOT NULL,
		applied_at timestamptz NOT NULL DEFAULT now());
		INSERT INTO appeals (id, tracking_hash, category, description) VALUES
		('00000000-0000-4000-8000-000000000001', decode(repeat('00', 32), 'hex'), 'anxiety', 'Test description');
		INSERT INTO messages (id, appeal_id, author, body, created_at) VALUES
		('00000000-0000-4000-8000-000000000002', '00000000-0000-4000-8000-000000000001', 'user', 'First', '2026-01-01'),
		('00000000-0000-4000-8000-000000000003', '00000000-0000-4000-8000-000000000001', 'user', 'Second', '2026-01-02');`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = isolated.Exec(ctx, "INSERT INTO schema_migrations (name, checksum) VALUES ($1, $2)", "001_initial.sql", checksum[:])
	if err != nil {
		t.Fatal(err)
	}
	if err = Migrate(ctx, isolated); err != nil {
		t.Fatal(err)
	}
	var last, count int64
	err = isolated.QueryRow(ctx, "SELECT (SELECT last_message_sequence FROM appeals), count(*) FROM messages WHERE sequence IN (1, 2)").Scan(&last, &count)
	if err != nil || last != 2 || count != 2 {
		t.Fatalf("legacy messages were not preserved: %v", err)
	}
}
