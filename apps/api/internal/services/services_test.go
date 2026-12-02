package services

import (
	"context"
	"log/slog"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/mspbots/tandem/apps/api/internal/repositories"
)

func begin(t *testing.T) (*Services, pgx.Tx) {
	t.Helper()
	url := os.Getenv("TANDEM_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TANDEM_TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	pool, err := repositories.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = tx.Rollback(ctx)
		pool.Close()
	})
	return New(Options{Store: repositories.New(tx), Log: slog.New(slog.DiscardHandler)}), tx
}

func exec(t *testing.T, tx pgx.Tx, statements ...string) {
	t.Helper()
	for _, statement := range statements {
		if _, err := tx.Exec(context.Background(), statement); err != nil {
			t.Fatal(err)
		}
	}
}
