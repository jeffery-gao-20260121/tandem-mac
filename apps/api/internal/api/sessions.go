package api

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/gorilla/securecookie"

	"github.com/mspbots/tandem/apps/api/internal/domain"
)

const (
	session  = "tandem_session"
	pending  = "tandem_login"
	lifetime = 8 * time.Hour
	window   = 10 * time.Minute
)

type cookies struct {
	sessions *securecookie.SecureCookie
	attempts *securecookie.SecureCookie
}

type viewerKey struct{}

func seal(secret string) cookies {
	hash := sha256.Sum256([]byte("hash:" + secret))
	block := sha256.Sum256([]byte("block:" + secret))
	return cookies{
		sessions: securecookie.New(hash[:], block[:]).MaxAge(int(lifetime.Seconds())),
		attempts: securecookie.New(hash[:], block[:]).MaxAge(int(window.Seconds())),
	}
}

func (h *handlers) authenticate(api huma.API) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		var email string
		received, err := huma.ReadCookie(ctx, session)
		if err != nil || h.cookies.sessions.Decode(session, received.Value, &email) != nil {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "Sign in first")
			return
		}
		person, err := h.services.Active(ctx.Context(), email)
		if errors.Is(err, domain.ErrMissing) {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "The account is not enabled or has been deactivated")
			return
		}
		if err != nil {
			_ = huma.WriteErr(api, ctx, http.StatusServiceUnavailable, unavailable, err)
			return
		}
		tag(ctx.Context(), "viewer", person.Email)
		next(huma.WithValue(ctx, viewerKey{}, person.Email))
	}
}

func viewer(ctx context.Context) string {
	email, _ := ctx.Value(viewerKey{}).(string)
	return email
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
