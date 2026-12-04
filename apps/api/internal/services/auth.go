package services

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"net/url"
	"strings"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (s *Services) OIDC() bool {
	return s.provider != nil
}

func (s *Services) Methods() models.Methods {
	if s.OIDC() {
		return models.Methods{Methods: []string{"oidc", "password"}}
	}
	return models.Methods{Methods: []string{"password"}}
}

func (s *Services) Begin(ctx context.Context, in models.LoginInput) (domain.Attempt, string, error) {
	attempt := domain.Attempt{State: domain.Random(43), Nonce: domain.Random(43), Verifier: domain.Random(64), Next: destination(in.Next)}
	target, err := s.provider.Authorize(ctx, attempt)
	if err != nil {
		return domain.Attempt{}, "", fmt.Errorf("start the sign-in: %w", err)
	}
	return attempt, target, nil
}

func (s *Services) Finish(ctx context.Context, attempt domain.Attempt, code string) (domain.Viewer, error) {
	claims, err := s.provider.Identify(ctx, attempt, code)
	if err != nil {
		return domain.Viewer{}, fmt.Errorf("sign in: %w", err)
	}
	email, err := claims.Identity()
	if err != nil {
		return domain.Viewer{}, err
	}
	admissions, err := s.store.Admissions(ctx, email)
	if err != nil {
		return domain.Viewer{}, fmt.Errorf("list the organizations of %s: %w", email, err)
	}
	viewer := domain.Viewer{Email: email, Started: s.now()}
	switch len(admissions) {
	case 0:
		return viewer, domain.ErrPending
	case 1:
		viewer.Organization, viewer.Member = admissions[0].ID, admissions[0].Member
	}
	return viewer, nil
}

func (s *Services) Administrator(ctx context.Context, password, ip string) (domain.Viewer, error) {
	given := sha256.Sum256([]byte(password))
	viewer := domain.Viewer{Admin: true, Started: s.now()}
	result := "success"
	if subtle.ConstantTimeCompare(given[:], s.password[:]) != 1 {
		result = "failure"
	}
	if err := record(ctx, s.store, audit{actor: viewer, action: "system.admin.login", details: map[string]string{"result": result, "ip": ip}}); err != nil {
		return domain.Viewer{}, err
	}
	if result != "success" {
		return domain.Viewer{}, domain.ErrInvalid
	}
	return viewer, nil
}

func destination(next string) string {
	parsed, err := url.Parse(next)
	if err != nil || parsed.Scheme != "" || parsed.Host != "" || !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.ContainsAny(next, "\\\r\n\t") {
		return "/"
	}
	return next
}
