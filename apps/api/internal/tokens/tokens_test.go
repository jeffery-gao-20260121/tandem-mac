package tokens_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"log/slog"
	"testing"

	"github.com/mspbots/tandem/apps/api/internal/database/databasetest"
	"github.com/mspbots/tandem/apps/api/internal/tokens"
)

const secret = "tdm_0123456789abcdefghijABCDEFGHIJ0123456789"

func TestVerify(t *testing.T) {
	db := databasetest.Begin(t)
	ctx := context.Background()
	hash := sha256.Sum256([]byte(secret))
	revoked := sha256.Sum256([]byte("tdm_9999999999abcdefghijABCDEFGHIJ0123456789"))
	for _, statement := range []string{
		`insert into namespaces (path, name) values ('rd', 'R&D'), ('rd/platform', 'Platform')`,
		`insert into people (email, name, namespace) values ('user@example.com', 'User', 'rd/platform')`,
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	var id string
	if err := db.QueryRow(ctx, `insert into tokens (email, hash, hint) values ('user@example.com', $1, '6789') returning id::text`, hash[:]).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `insert into tokens (email, hash, hint, revoked) values ('user@example.com', $1, '6789', now())`, revoked[:]); err != nil {
		t.Fatal(err)
	}
	store := tokens.New(db, slog.New(slog.DiscardHandler))

	holder, err := store.Verify(ctx, secret, "203.0.113.7")
	if err != nil || holder != (tokens.Holder{ID: id, Email: "user@example.com", Namespace: "rd/platform"}) {
		t.Fatalf("holder = %+v, %v", holder, err)
	}
	var seen bool
	var ip string
	if err := db.QueryRow(ctx, `select seen is not null, host(ip) from tokens where id = $1`, id).Scan(&seen, &ip); err != nil || !seen || ip != "203.0.113.7" {
		t.Fatalf("usage = %v %q %v", seen, ip, err)
	}
	for _, token := range []string{"tdm_9999999999abcdefghijABCDEFGHIJ0123456789", "tdm_short", "not-a-token"} {
		if _, err := store.Verify(ctx, token, ""); !errors.Is(err, tokens.ErrInvalid) {
			t.Errorf("%s: error = %v", token, err)
		}
	}
	if _, err := db.Exec(ctx, `update people set active = false where email = 'user@example.com'`); err != nil {
		t.Fatal(err)
	}
	if _, err := tokens.New(db, slog.New(slog.DiscardHandler)).Verify(ctx, secret, ""); !errors.Is(err, tokens.ErrInvalid) {
		t.Fatalf("inactive person: error = %v", err)
	}
}
