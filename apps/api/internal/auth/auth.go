package auth

import (
	"cmp"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gorilla/securecookie"
	"golang.org/x/oauth2"

	"github.com/mspbots/tandem/apps/api/internal/config"
	"github.com/mspbots/tandem/apps/api/internal/namespaces"
	"github.com/mspbots/tandem/apps/api/internal/server"
)

const (
	session  = "tandem_session"
	pending  = "tandem_login"
	lifetime = 8 * time.Hour
	window   = 10 * time.Minute
)

type People interface {
	Person(ctx context.Context, email string) (namespaces.Person, error)
}

type Auth struct {
	oauth    oauth2.Config
	verifier *oidc.IDTokenVerifier
	sessions *securecookie.SecureCookie
	attempts *securecookie.SecureCookie
	people   People
}

type attempt struct {
	State    string
	Nonce    string
	Verifier string
	Next     string
}

type viewerKey struct{}

func New(ctx context.Context, entra config.Entra, origin, secret string, people People) (*Auth, error) {
	if len(secret) < 32 {
		return nil, errors.New("auth: AUTH_SECRET must be at least 32 characters")
	}
	base, err := url.Parse(origin)
	if err != nil || base.Scheme == "" || base.Host == "" {
		return nil, fmt.Errorf("auth: invalid BASE_URL %q", origin)
	}
	provider, err := oidc.NewProvider(ctx, entra.Issuer)
	if err != nil {
		return nil, fmt.Errorf("auth: discover %s: %w", entra.Issuer, err)
	}
	hash := sha256.Sum256([]byte("hash:" + secret))
	block := sha256.Sum256([]byte("block:" + secret))
	sessions := securecookie.New(hash[:], block[:]).MaxAge(int(lifetime.Seconds()))
	attempts := securecookie.New(hash[:], block[:]).MaxAge(int(window.Seconds()))
	return &Auth{
		oauth: oauth2.Config{
			ClientID:     entra.Client,
			ClientSecret: entra.Secret,
			Endpoint:     provider.Endpoint(),
			RedirectURL:  base.JoinPath("/api/auth/callback").String(),
			Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
		},
		verifier: provider.Verifier(&oidc.Config{ClientID: entra.Client}),
		sessions: sessions,
		attempts: attempts,
		people:   people,
	}, nil
}

func (a *Auth) Login(w http.ResponseWriter, r *http.Request) {
	try := attempt{
		State:    oauth2.GenerateVerifier(),
		Nonce:    oauth2.GenerateVerifier(),
		Verifier: oauth2.GenerateVerifier(),
		Next:     destination(r.URL.Query().Get("next")),
	}
	value, err := a.attempts.Encode(pending, try)
	if err != nil {
		server.Fail(w, http.StatusInternalServerError, "internal", "cannot start sign-in")
		return
	}
	http.SetCookie(w, cookie(pending, value, "/api/auth", int(window.Seconds())))
	http.Redirect(w, r, a.oauth.AuthCodeURL(try.State, oidc.Nonce(try.Nonce), oauth2.S256ChallengeOption(try.Verifier)), http.StatusFound)
}

func (a *Auth) Callback(w http.ResponseWriter, r *http.Request) {
	var try attempt
	received, err := r.Cookie(pending)
	if err != nil || a.attempts.Decode(pending, received.Value, &try) != nil || r.URL.Query().Get("state") != try.State {
		server.Fail(w, http.StatusBadRequest, "invalid_request", "sign-in expired, start again")
		return
	}
	http.SetCookie(w, cookie(pending, "", "/api/auth", -1))
	email, err := a.identify(r.Context(), r.URL.Query().Get("code"), try)
	if err != nil {
		server.Fail(w, http.StatusBadRequest, "invalid_request", "sign-in failed")
		return
	}
	person, err := a.people.Person(r.Context(), email)
	if errors.Is(err, namespaces.ErrMissing) || (err == nil && !person.Active) {
		http.Redirect(w, r, "/pending", http.StatusFound)
		return
	}
	if err != nil {
		server.Fail(w, http.StatusServiceUnavailable, "unavailable", "database unavailable")
		return
	}
	value, err := a.sessions.Encode(session, person.Email)
	if err != nil {
		server.Fail(w, http.StatusInternalServerError, "internal", "cannot start session")
		return
	}
	http.SetCookie(w, cookie(session, value, "/", 0))
	http.Redirect(w, r, try.Next, http.StatusFound)
}

func (a *Auth) Logout(w http.ResponseWriter, _ *http.Request) {
	http.SetCookie(w, cookie(session, "", "/", -1))
	w.WriteHeader(http.StatusNoContent)
}

func (a *Auth) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var email string
		received, err := r.Cookie(session)
		if err != nil || a.sessions.Decode(session, received.Value, &email) != nil {
			server.Fail(w, http.StatusUnauthorized, "unauthenticated", "sign in first")
			return
		}
		person, err := a.people.Person(r.Context(), email)
		if errors.Is(err, namespaces.ErrMissing) || (err == nil && !person.Active) {
			server.Fail(w, http.StatusUnauthorized, "unauthenticated", "account is not active")
			return
		}
		if err != nil {
			server.Fail(w, http.StatusServiceUnavailable, "unavailable", "database unavailable")
			return
		}
		server.Tag(r.Context(), "viewer", person.Email)
		next.ServeHTTP(w, r.WithContext(With(r.Context(), person.Email)))
	})
}

func With(ctx context.Context, email string) context.Context {
	return context.WithValue(ctx, viewerKey{}, email)
}

func Viewer(ctx context.Context) string {
	email, _ := ctx.Value(viewerKey{}).(string)
	return email
}

func (a *Auth) identify(ctx context.Context, code string, try attempt) (string, error) {
	token, err := a.oauth.Exchange(ctx, code, oauth2.VerifierOption(try.Verifier))
	if err != nil {
		return "", fmt.Errorf("exchange code: %w", err)
	}
	raw, ok := token.Extra("id_token").(string)
	if !ok {
		return "", errors.New("no id_token in response")
	}
	id, err := a.verifier.Verify(ctx, raw)
	if err != nil {
		return "", fmt.Errorf("verify id_token: %w", err)
	}
	if id.Nonce != try.Nonce {
		return "", errors.New("nonce mismatch")
	}
	var claims struct {
		Email    string `json:"email"`
		Username string `json:"preferred_username"`
	}
	if err := id.Claims(&claims); err != nil {
		return "", fmt.Errorf("read claims: %w", err)
	}
	email := strings.ToLower(strings.TrimSpace(cmp.Or(claims.Email, claims.Username)))
	if !strings.Contains(email, "@") {
		return "", errors.New("no email claim")
	}
	return email, nil
}

func cookie(name, value, path string, age int) *http.Cookie {
	return &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		MaxAge:   age,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
}

func destination(next string) string {
	if !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.HasPrefix(next, "/\\") {
		return "/"
	}
	return next
}
