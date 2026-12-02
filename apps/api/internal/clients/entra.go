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
	Client string `env:"ID,required"`
	Secret string `env:"SECRET,required"`
	Issuer string `env:"ISSUER,required"`
}

type Entra struct {
	oauth    oauth2.Config
	verifier *oidc.IDTokenVerifier
}

func NewEntra(ctx context.Context, identity Identity, callback string) (*Entra, error) {
	provider, err := oidc.NewProvider(ctx, identity.Issuer)
	if err != nil {
		return nil, fmt.Errorf("读取 %s 的 OIDC 配置失败：%w", identity.Issuer, err)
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
		return "", fmt.Errorf("用授权码换令牌失败：%w", err)
	}
	raw, ok := token.Extra("id_token").(string)
	if !ok {
		return "", errors.New("响应里没有 id_token")
	}
	id, err := e.verifier.Verify(ctx, raw)
	if err != nil {
		return "", fmt.Errorf("校验 id_token 失败：%w", err)
	}
	if id.Nonce != a.Nonce {
		return "", errors.New("nonce 不一致")
	}
	var claims struct {
		Email    string `json:"email"`
		Username string `json:"preferred_username"`
	}
	if err := id.Claims(&claims); err != nil {
		return "", fmt.Errorf("读取 id_token 的声明失败：%w", err)
	}
	email := strings.ToLower(strings.TrimSpace(cmp.Or(claims.Email, claims.Username)))
	if !strings.Contains(email, "@") {
		return "", errors.New("id_token 里没有邮箱")
	}
	return email, nil
}
