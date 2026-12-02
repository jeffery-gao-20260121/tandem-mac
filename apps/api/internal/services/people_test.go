package services

import (
	"context"
	"errors"
	"testing"

	"github.com/mspbots/tandem/apps/api/internal/domain"
)

func TestActiveIgnoresCaseAndStoppedPeople(t *testing.T) {
	s, tx := begin(t)
	ctx := context.Background()
	exec(t, tx,
		`insert into namespaces (path, name) values ('rd', 'R&D'), ('rd/platform', 'Platform')`,
		`insert into people (email, name, namespace, active) values ('user@example.com', 'User', 'rd/platform', true), ('gone@example.com', 'Gone', 'rd', false)`,
	)

	person, err := s.Active(ctx, "User@Example.com")
	if err != nil || person != (domain.Person{Email: "user@example.com", Name: "User", Namespace: "rd/platform", Active: true}) {
		t.Fatalf("person = %+v, %v", person, err)
	}
	for _, email := range []string{"nobody@example.com", "gone@example.com"} {
		if _, err := s.Active(ctx, email); !errors.Is(err, domain.ErrMissing) {
			t.Errorf("%s: error = %v", email, err)
		}
	}
}
