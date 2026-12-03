package api

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/mspbots/tandem/apps/api/internal/domain"
)

const keyQuota = 60

type callerKey struct{}

func (h *handlers) authorize(ctx huma.Context, next func(huma.Context)) {
	request, w := humago.Unwrap(ctx)
	key, ok := h.bearer(w, request)
	if !ok {
		return
	}
	if h.limiter.OnLimit(w, request, key.ID) {
		refuse(w, http.StatusTooManyRequests, "rate_limited", "Too many requests")
		return
	}
	next(huma.WithValue(ctx, callerKey{}, key))
}

func (h *handlers) bearer(w http.ResponseWriter, r *http.Request) (domain.Key, bool) {
	scheme, secret, _ := strings.Cut(r.Header.Get("Authorization"), " ")
	secret = strings.TrimSpace(secret)
	if !strings.EqualFold(scheme, "Bearer") || secret == "" {
		challenge(w, http.StatusUnauthorized, "invalid_key", "Send an API key in the Authorization header", "")
		return domain.Key{}, false
	}
	if domain.IsToken(secret) {
		challenge(w, http.StatusUnauthorized, "invalid_key", "This is a personal token of the plugin, use an API key", `error="invalid_token"`)
		return domain.Key{}, false
	}
	key, err := h.services.Authenticate(r.Context(), domain.Credential{Secret: secret, IP: address(r)})
	if errors.Is(err, domain.ErrInvalid) {
		challenge(w, http.StatusUnauthorized, "invalid_key", "The API key is invalid, revoked or expired, or its organization or member is deactivated", `error="invalid_token"`)
		return domain.Key{}, false
	}
	if err != nil {
		tag(r.Context(), "error", err.Error())
		refuse(w, http.StatusServiceUnavailable, "unavailable", unavailable)
		return domain.Key{}, false
	}
	tag(r.Context(), "key", key.ID)
	return key, true
}

func caller(ctx context.Context) domain.Key {
	value, _ := ctx.Value(callerKey{}).(domain.Key)
	return value
}

func challenge(w http.ResponseWriter, status int, code, message, attributes string) {
	w.Header().Set("WWW-Authenticate", authenticate(attributes))
	refuse(w, status, code, message)
}

func authenticate(attributes string) string {
	value := `Bearer realm="tandem"`
	if attributes != "" {
		value += ", " + attributes
	}
	return value
}
