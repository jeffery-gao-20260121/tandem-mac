package clients

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"
	"sync"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/mspbots/tandem/apps/api/internal/domain"
)

type OIDC struct {
	issuer   string
	config   oauth2.Config
	http     *http.Client
	mutex    sync.Mutex
	provider *oidc.Provider
}

func NewOIDC(issuer, client, secret, callback string, h *http.Client) *OIDC {
	return &OIDC{
		issuer: issuer,
		config: oauth2.Config{ClientID: client, ClientSecret: secret, RedirectURL: callback, Scopes: []string{oidc.ScopeOpenID, "email", "profile"}},
		http:   h,
	}
}

func (o *OIDC) Authorize(ctx context.Context, a domain.Attempt) (string, error) {
	config, _, err := o.discover(ctx)
	if err != nil {
		return "", err
	}
	return config.AuthCodeURL(a.State, oauth2.S256ChallengeOption(a.Verifier), oidc.Nonce(a.Nonce)), nil
}

func (o *OIDC) Identify(ctx context.Context, a domain.Attempt, code string) (domain.Claims, error) {
	config, provider, err := o.discover(ctx)
	if err != nil {
		return domain.Claims{}, err
	}
	ctx = oidc.ClientContext(ctx, o.http)
	token, err := config.Exchange(ctx, code, oauth2.VerifierOption(a.Verifier))
	if err != nil {
		return domain.Claims{}, fmt.Errorf("exchange the authorization code: %w", err)
	}
	raw, ok := token.Extra("id_token").(string)
	if !ok {
		return domain.Claims{}, errors.New("the token response has no id_token")
	}
	id, err := provider.Verifier(&oidc.Config{ClientID: config.ClientID}).Verify(ctx, raw)
	if err != nil {
		return domain.Claims{}, fmt.Errorf("verify the id_token: %w", err)
	}
	if subtle.ConstantTimeCompare([]byte(id.Nonce), []byte(a.Nonce)) != 1 {
		return domain.Claims{}, errors.New("the nonce of the id_token does not match")
	}
	var claims domain.Claims
	if err := id.Claims(&claims); err != nil {
		return domain.Claims{}, fmt.Errorf("read the id_token claims: %w", err)
	}
	return claims, nil
}

func (o *OIDC) discover(ctx context.Context) (oauth2.Config, *oidc.Provider, error) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	if o.provider == nil {
		provider, err := oidc.NewProvider(oidc.ClientContext(ctx, o.http), o.issuer)
		if err != nil {
			return o.config, nil, fmt.Errorf("discover the OIDC configuration of %s: %w", o.issuer, err)
		}
		o.provider = provider
		o.config.Endpoint = provider.Endpoint()
	}
	return o.config, o.provider, nil
}
