package namespaces_test

import (
	"context"
	"errors"
	"testing"

	"github.com/mspbots/tandem/apps/api/internal/database/databasetest"
	"github.com/mspbots/tandem/apps/api/internal/namespaces"
)

func TestPersonAndAllowed(t *testing.T) {
	db := databasetest.Begin(t)
	ctx := context.Background()
	for _, statement := range []string{
		`insert into namespaces (path, name) values ('rd', 'R&D'), ('rd/platform', 'Platform'), ('rd/data', 'Data'), ('it', 'IT'), ('it/ops', 'Ops'), ('sales', 'Sales')`,
		`insert into people (email, name, namespace, active) values
			('user@example.com', 'User', 'rd/platform', true),
			('lead@example.com', 'Lead', 'sales', true),
			('ops@example.com', 'Ops', 'it/ops', true),
			('gone@example.com', 'Gone', 'it', false)`,
		`insert into grants (prefix, principal, role) values
			('rd/platform', 'user:lead@example.com', 'admin'),
			('rd', 'namespace:it', 'write'),
			('rd/data', 'namespace:it', 'admin'),
			('*', 'user:gone@example.com', 'admin')`,
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	store := namespaces.New(db)

	person, err := store.Person(ctx, "User@Example.com")
	if err != nil || person != (namespaces.Person{Email: "user@example.com", Name: "User", Namespace: "rd/platform", Active: true}) {
		t.Fatalf("person = %+v, %v", person, err)
	}
	if _, err := store.Person(ctx, "nobody@example.com"); !errors.Is(err, namespaces.ErrMissing) {
		t.Fatalf("missing person: %v", err)
	}

	cases := []struct {
		viewer, role, namespace string
		want                    bool
	}{
		{"lead@example.com", "admin", "rd/platform", true},
		{"lead@example.com", "admin", "rd/platform/team", true},
		{"lead@example.com", "admin", "rd/platform2", false},
		{"lead@example.com", "admin", "rd/data", false},
		{"ops@example.com", "write", "rd/platform", true},
		{"ops@example.com", "admin", "rd/platform", false},
		{"ops@example.com", "admin", "rd/data/lake", true},
		{"user@example.com", "read", "rd/platform", false},
		{"gone@example.com", "admin", "rd/platform", false},
	}
	for _, c := range cases {
		got, err := store.Allowed(ctx, c.viewer, c.role, c.namespace)
		if err != nil || got != c.want {
			t.Errorf("%s %s on %s = %v, %v", c.viewer, c.role, c.namespace, got, err)
		}
	}
}

func TestBootstrapOnlyOnAnEmptyGrantTable(t *testing.T) {
	db := databasetest.Begin(t)
	ctx := context.Background()
	if _, err := db.Exec(ctx, `delete from grants`); err != nil {
		t.Fatal(err)
	}
	store := namespaces.New(db)

	if err := store.Bootstrap(ctx, "First@Example.com"); err != nil {
		t.Fatal(err)
	}
	if err := store.Bootstrap(ctx, "second@example.com"); err != nil {
		t.Fatal(err)
	}

	var principals []string
	rows, err := db.Query(ctx, `select principal from grants where prefix = '*' and role = 'admin'`)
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
