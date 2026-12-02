package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

func (s *Services) Bootstrap(ctx context.Context, email string) error {
	if err := s.store.Bootstrap(ctx, strings.ToLower(email)); err != nil {
		return fmt.Errorf("grant the first admin: %w", err)
	}
	return nil
}

func (s *Services) allow(ctx context.Context, viewer, email string) (domain.Person, error) {
	person, err := s.person(ctx, email)
	if err != nil {
		return person, err
	}
	allowed, err := s.store.Allowed(ctx, schemas.AllowedParams{Viewer: strings.ToLower(viewer), Role: schemas.RoleAdmin, Namespace: person.Namespace})
	if err != nil {
		return person, fmt.Errorf("check the admin grant: %w", err)
	}
	if !allowed {
		return person, domain.ErrForbidden
	}
	return person, nil
}
