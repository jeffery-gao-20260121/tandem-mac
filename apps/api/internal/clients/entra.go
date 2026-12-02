package clients

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/mspbots/tandem/apps/api/internal/domain"
)

type Identity struct {
	Client string
	Secret string
	Issuer string
}

type Entra struct {
	oauth    oauth2.Config
	verifier *oidc.IDTokenVerifier
}

func NewEntra(ctx context.Context, identity Identity, callback string) (*Entra, error) {
	provider, err := oidc.NewProvider(ctx, identity.Issuer)
	if err != nil {
		return nil, fmt.Errorf("discover the OIDC configuration of %s: %w", identity.Issuer, err)
	}
	return &Entra{
		oauth: oauth2.Config{
			ClientID:     identity.Client,
			ClientSecret: identity.Secret,
			Endpoint:     provider.Endpoint(),
			RedirectURL:  callback,
			Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
		},
		verifier: provider.Verifier(&oidc.Config{ClientID: identity.Client}),
	}, nil
}

func (e *Entra) Begin(next string) (domain.Attempt, string) {
	a := domain.Attempt{State: oauth2.GenerateVerifier(), Nonce: oauth2.GenerateVerifier(), Verifier: oauth2.GenerateVerifier(), Next: next}
	return a, e.oauth.AuthCodeURL(a.State, oidc.Nonce(a.Nonce), oauth2.S256ChallengeOption(a.Verifier))
}

func (e *Entra) Identify(ctx context.Context, code string, a domain.Attempt) (string, error) {
	token, err := e.oauth.Exchange(ctx, code, oauth2.VerifierOption(a.Verifier))
	if err != nil {
		return "", fmt.Errorf("exchange the authorization code: %w", err)
	}
	raw, ok := token.Extra("id_token").(string)
	if !ok {
		return "", errors.New("the response has no id_token")
	}
	id, err := e.verifier.Verify(ctx, raw)
	if err != nil {
		return "", fmt.Errorf("verify the id_token: %w", err)
	}
	if id.Nonce != a.Nonce {
		return "", errors.New("the nonce does not match")
	}
	var claims struct {
		Email    string `json:"email"`
		Username string `json:"preferred_username"`
	}
	if err := id.Claims(&claims); err != nil {
		return "", fmt.Errorf("read the id_token claims: %w", err)
	}
	email := strings.ToLower(strings.TrimSpace(cmp.Or(claims.Email, claims.Username)))
	if !strings.Contains(email, "@") {
		return "", errors.New("the id_token has no email")
	}
	return email, nil
}
