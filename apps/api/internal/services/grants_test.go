package services

import (
	"context"
	"errors"
	"testing"

	"github.com/mspbots/tandem/apps/api/internal/domain"
)

func TestAllowFollowsPrefixesAndNamespaces(t *testing.T) {
	s, tx := begin(t)
	ctx := context.Background()
	exec(t, tx,
		`insert into namespaces (path, name) values ('rd', 'R&D'), ('rd/platform', 'Platform'), ('rd/platform/team', 'Team'), ('rd/platform2', 'Platform 2'), ('rd/data', 'Data'), ('rd/data/lake', 'Lake'), ('it', 'IT'), ('it/ops', 'Ops'), ('sales', 'Sales')`,
		`insert into people (email, name, namespace, active) values
			('user@example.com', 'User', 'rd/platform', true),
			('team@example.com', 'Team', 'rd/platform/team', true),
			('other@example.com', 'Other', 'rd/platform2', true),
			('data@example.com', 'Data', 'rd/data', true),
			('lake@example.com', 'Lake', 'rd/data/lake', true),
			('lead@example.com', 'Lead', 'sales', true),
			('ops@example.com', 'Ops', 'it/ops', true),
			('gone@example.com', 'Gone', 'it', false)`,
		`insert into grants (prefix, principal, role) values
			('rd/platform', 'user:lead@example.com', 'admin'),
			('rd', 'namespace:it', 'write'),
			('rd/data', 'namespace:it', 'admin'),
			('*', 'user:gone@example.com', 'admin')`,
	)
	cases := []struct {
		viewer, email string
		want          bool
	}{
		{"lead@example.com", "user@example.com", true},
		{"lead@example.com", "team@example.com", true},
		{"lead@example.com", "other@example.com", false},
		{"lead@example.com", "data@example.com", false},
		{"ops@example.com", "user@example.com", false},
		{"ops@example.com", "lake@example.com", true},
		{"user@example.com", "user@example.com", false},
		{"gone@example.com", "user@example.com", false},
	}
	for _, c := range cases {
		_, err := s.allow(ctx, c.viewer, c.email)
		if got := err == nil; got != c.want || err != nil && !errors.Is(err, domain.ErrForbidden) {
			t.Errorf("%s viewing %s = %v", c.viewer, c.email, err)
		}
	}
}

func TestBootstrapOnlyOnAnEmptyGrantTable(t *testing.T) {
	s, tx := begin(t)
	ctx := context.Background()
	exec(t, tx, `delete from grants`)

	if err := s.Bootstrap(ctx, "First@Example.com"); err != nil {
		t.Fatal(err)
	}
	if err := s.Bootstrap(ctx, "second@example.com"); err != nil {
		t.Fatal(err)
	}

	var principals []string
	rows, err := tx.Query(ctx, `select principal from grants where prefix = '*' and role = 'admin'`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var principal string
		if err := rows.Scan(&principal); err != nil {
			t.Fatal(err)
		}
		principals = append(principals, principal)
	}
	if len(principals) != 1 || principals[0] != "user:first@example.com" {
		t.Fatalf("principals = %v", principals)
	}
}
