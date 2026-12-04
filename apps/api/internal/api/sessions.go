package api

import (
	"context"
	"crypto/hkdf"
	"crypto/sha256"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/gorilla/securecookie"

	"github.com/mspbots/tandem/apps/api/internal/domain"
)

const (
	sessionCookie = "tandem_session"
	attemptCookie = "tandem_login"
)

type cookies struct {
	sessions *securecookie.SecureCookie
	attempts *securecookie.SecureCookie
}

type viewerKey struct{}

func seal(secret string) cookies {
	hash := derive(secret, "tandem session signing")
	block := derive(secret, "tandem session encryption")
	return cookies{
		sessions: securecookie.New(hash, block).MaxAge(int(domain.SessionLifetime.Seconds())).SetSerializer(securecookie.JSONEncoder{}),
		attempts: securecookie.New(hash, block).MaxAge(int(domain.AttemptLifetime.Seconds())).SetSerializer(securecookie.JSONEncoder{}),
	}
}

func derive(secret, purpose string) []byte {
	key, _ := hkdf.Key(sha256.New, []byte(secret), nil, purpose, 32)
	return key
}

func (h *handlers) authenticate(api huma.API) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		if ctx.Header("Authorization") != "" {
			request, w := humago.Unwrap(ctx)
			key, ok := h.bearer(w, request)
			if !ok {
				return
			}
			if key.Level == domain.LevelSystem {
				_ = huma.WriteErr(api, ctx, http.StatusForbidden, "System keys cannot call the website API")
				return
			}
			v := domain.Viewer{Email: key.Email, Organization: key.Organization, Member: key.Member, Confined: true, Key: &key}
			tag(ctx.Context(), "viewer", v.Label())
			next(huma.WithValue(huma.WithValue(ctx, viewerKey{}, v), callerKey{}, key))
			return
		}
		var v domain.Viewer
		received, err := huma.ReadCookie(ctx, sessionCookie)
		if err != nil || h.cookies.sessions.Decode(sessionCookie, received.Value, &v) != nil {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "Sign in first")
			return
		}
		err = h.services.Validate(ctx.Context(), v)
		if errors.Is(err, domain.ErrInvalid) {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "The session has expired, or the member or organization has been deactivated")
			return
		}
		if err != nil {
			_ = huma.WriteErr(api, ctx, http.StatusServiceUnavailable, unavailable, err)
			return
		}
		tag(ctx.Context(), "viewer", v.Label())
		next(huma.WithValue(ctx, viewerKey{}, v))
	}
}

func viewer(ctx context.Context) domain.Viewer {
	value, _ := ctx.Value(viewerKey{}).(domain.Viewer)
	return value
}

func (h *handlers) issue(v domain.Viewer) (http.Cookie, error) {
	value, err := h.cookies.sessions.Encode(sessionCookie, v)
	if err != nil {
		return http.Cookie{}, err
	}
	return cookie(sessionCookie, value, "/", 0), nil
}

func cookie(name, value, path string, age int) http.Cookie {
	return http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		MaxAge:   age,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
}
