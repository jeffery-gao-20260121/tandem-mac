package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/go-chi/httprate"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
)

const (
	configQuota = 10
	uploadQuota = 60
)

type holderKey struct{}

func (h *handlers) tokened(api huma.API, quota int) huma.API {
	group := huma.NewGroup(api)
	group.UseSimpleModifier(func(op *huma.Operation) { op.Security = []map[string][]string{{"token": {}}} })
	group.UseMiddleware(h.verify(httprate.NewRateLimiter(quota, time.Minute)))
	return group
}

func (h *handlers) verify(limiter *httprate.RateLimiter) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		request, w := humago.Unwrap(ctx)
		scheme, secret, _ := strings.Cut(ctx.Header("Authorization"), " ")
		secret = strings.TrimSpace(secret)
		if !strings.EqualFold(scheme, "Bearer") || secret == "" {
			challenge(w, http.StatusUnauthorized, "invalid_token", "Send the personal token in the Authorization header", "")
			return
		}
		holder, err := h.services.Verify(ctx.Context(), domain.Credential{Secret: secret, IP: address(request), Agent: request.UserAgent()})
		if errors.Is(err, domain.ErrInvalid) {
			challenge(w, http.StatusUnauthorized, "invalid_token", "The token is invalid or revoked, or its organization or member is deactivated", `error="invalid_token"`)
			return
		}
		if err != nil {
			tag(ctx.Context(), "error", err.Error())
			refuse(w, http.StatusServiceUnavailable, "unavailable", unavailable)
			return
		}
		tag(ctx.Context(), "token", holder.ID, "plugin", domain.ParseAgent(request.UserAgent()).Plugin)
		if limiter.OnLimit(w, request, holder.ID) {
			refuse(w, http.StatusTooManyRequests, "rate_limited", "Too many requests")
			return
		}
		next(huma.WithValue(ctx, holderKey{}, holder))
	}
}

func holder(ctx context.Context) domain.Holder {
	value, _ := ctx.Value(holderKey{}).(domain.Holder)
	return value
}

func (h *handlers) ListMyTokens(ctx context.Context, in *models.TokensInput) (*models.Listing[models.Page[models.Token]], error) {
	page, err := h.services.MyTokens(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "tokens", err)
}

func (h *handlers) RevokeMyToken(ctx context.Context, in *models.TokenPath) (*struct{}, error) {
	return nil, h.services.RevokeMyToken(ctx, viewer(ctx), *in)
}

func (h *handlers) ListAdminTokens(ctx context.Context, in *models.TokensInput) (*models.Listing[models.Page[models.Token]], error) {
	page, err := h.services.Tokens(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "tokens", err)
}

func (h *handlers) RevokeAdminToken(ctx context.Context, in *models.TokenPath) (*struct{}, error) {
	return nil, h.services.RevokeToken(ctx, viewer(ctx), *in)
}

func (h *handlers) GetConfig(ctx context.Context, _ *struct{}) (*models.Output[models.Config], error) {
	return respond(h.services.Config(ctx, holder(ctx)))
}

func (h *handlers) GetTokenReporting(ctx context.Context, in *models.DaysInput) (*models.Output[models.Reporting], error) {
	return respond(h.services.Reporting(ctx, viewer(ctx), *in))
}
