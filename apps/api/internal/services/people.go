package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
)

func (s *Services) Active(ctx context.Context, email string) (domain.Person, error) {
	person, err := s.person(ctx, email)
	if err == nil && !person.Active {
		return domain.Person{}, domain.ErrMissing
	}
	return person, err
}

func (s *Services) person(ctx context.Context, email string) (domain.Person, error) {
	row, err := s.store.Person(ctx, strings.ToLower(email))
	if repositories.Missing(err) {
		return domain.Person{}, domain.ErrMissing
	}
	if err != nil {
		return domain.Person{}, fmt.Errorf("查询 %s 失败：%w", email, err)
	}
	return domain.Person{Email: row.Email, Name: row.Name, Namespace: row.Namespace, Active: row.Active}, nil
}
