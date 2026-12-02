package services

import (
	"context"
	"crypto/sha256"
	"errors"
	"log/slog"
	"testing"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
)

const secret = "tdm_0123456789abcdefghijABCDEFGHIJ0123456789"

func TestVerify(t *testing.T) {
	s, tx := begin(t)
	ctx := context.Background()
	hash := sha256.Sum256([]byte(secret))
	revoked := sha256.Sum256([]byte("tdm_9999999999abcdefghijABCDEFGHIJ0123456789"))
	exec(t, tx,
		`insert into namespaces (path, name) values ('rd', 'R&D'), ('rd/platform', 'Platform')`,
		`insert into people (email, name, namespace) values ('user@example.com', 'User', 'rd/platform')`,
	)
	var id string
	if err := tx.QueryRow(ctx, `insert into tokens (email, hash, hint) values ('user@example.com', $1, '6789') returning id::text`, hash[:]).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `insert into tokens (email, hash, hint, revoked) values ('user@example.com', $1, '6789', now())`, revoked[:]); err != nil {
		t.Fatal(err)
	}

	holder, err := s.Verify(ctx, secret, "203.0.113.7")
	if err != nil || holder != (domain.Holder{ID: id, Email: "user@example.com", Namespace: "rd/platform"}) {
		t.Fatalf("holder = %+v, %v", holder, err)
	}
	var seen bool
	var ip string
	if err := tx.QueryRow(ctx, `select seen is not null, host(ip) from tokens where id = $1`, id).Scan(&seen, &ip); err != nil || !seen || ip != "203.0.113.7" {
		t.Fatalf("usage = %v %q %v", seen, ip, err)
	}
	for _, token := range []string{"tdm_9999999999abcdefghijABCDEFGHIJ0123456789", "tdm_short", "not-a-token"} {
		if _, err := s.Verify(ctx, token, ""); !errors.Is(err, domain.ErrInvalid) {
			t.Errorf("%s: error = %v", token, err)
		}
	}
	exec(t, tx, `update people set active = false where email = 'user@example.com'`)
	fresh := New(Options{Store: repositories.New(tx), Log: slog.New(slog.DiscardHandler)})
	if _, err := fresh.Verify(ctx, secret, ""); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("inactive person: error = %v", err)
	}
}
