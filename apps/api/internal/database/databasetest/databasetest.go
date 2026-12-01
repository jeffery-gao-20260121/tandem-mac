package databasetest

import (
	"context"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/mspbots/tandem/apps/api/internal/database"
)

var (
	once    sync.Once
	failure error
)

func Begin(t *testing.T) pgx.Tx {
	t.Helper()
	url := os.Getenv("TANDEM_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TANDEM_TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	once.Do(func() { failure = database.Migrate(ctx, url) })
	if failure != nil {
		t.Fatalf("migrate: %v", failure)
	}
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	t.Cleanup(func() {
		_ = tx.Rollback(ctx)
		_ = conn.Close(ctx)
	})
	return tx
}
