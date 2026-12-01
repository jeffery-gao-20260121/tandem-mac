package namespaces

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/mspbots/tandem/apps/api/internal/database"
)

var ErrMissing = errors.New("person not found")

type Person struct {
	Email     string
	Name      string
	Namespace string
	Active    bool
}

type Store struct {
	queries *database.Queries
}

func New(db database.DBTX) *Store {
	return &Store{queries: database.New(db)}
}

func (s *Store) Person(ctx context.Context, email string) (Person, error) {
	row, err := s.queries.Person(ctx, strings.ToLower(email))
	if errors.Is(err, pgx.ErrNoRows) {
		return Person{}, ErrMissing
	}
	if err != nil {
		return Person{}, fmt.Errorf("person %s: %w", email, err)
	}
	return Person{Email: row.Email, Name: row.Name, Namespace: row.Namespace, Active: row.Active}, nil
}

func (s *Store) Allowed(ctx context.Context, viewer, role, namespace string) (bool, error) {
	allowed, err := s.queries.Allowed(ctx, database.AllowedParams{Viewer: strings.ToLower(viewer), Role: database.Role(role), Namespace: namespace})
	if err != nil {
		return false, fmt.Errorf("check %s role: %w", role, err)
	}
	return allowed, nil
}

func (s *Store) Bootstrap(ctx context.Context, email string) error {
	if err := s.queries.Bootstrap(ctx, strings.ToLower(email)); err != nil {
		return fmt.Errorf("bootstrap admin: %w", err)
	}
	return nil
}
