package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/mspbots/tandem/apps/api/internal/domain"
)

func (s *Services) Begin(next string) (domain.Attempt, string) {
	return s.provider.Begin(destination(next))
}

func (s *Services) SignIn(ctx context.Context, code string, attempt domain.Attempt) (domain.Person, error) {
	email, err := s.provider.Identify(ctx, code, attempt)
	if err != nil {
		return domain.Person{}, fmt.Errorf("%w：%w", domain.ErrInvalid, err)
	}
	return s.Active(ctx, email)
}

func destination(next string) string {
	if !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.HasPrefix(next, "/\\") {
		return "/"
	}
	return next
}
