package api

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
)

const (
	guardQuota = 10
	strikes    = 5
	lockout    = 15 * time.Minute
)

type streak struct {
	count int
	last  time.Time
}

type addressKey struct{}

func (h *handlers) guarded(api huma.API) huma.API {
	group := huma.NewGroup(api)
	group.UseMiddleware(h.gate)
	return group
}

func (h *handlers) gate(ctx huma.Context, next func(huma.Context)) {
	request, w := humago.Unwrap(ctx)
	ip := address(request)
	if current, found := h.streaks.Get(ip); found && current.count >= strikes {
		if wait := lockout - time.Since(current.last); wait > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
			refuse(w, http.StatusTooManyRequests, "rate_limited", "Too many failed attempts from this address, try again later")
			return
		}
	}
	if h.guard.OnLimit(w, request, ip) {
		refuse(w, http.StatusTooManyRequests, "rate_limited", "Too many requests")
		return
	}
	next(huma.WithValue(ctx, addressKey{}, ip))
}

func (h *handlers) ExchangeInstallCode(ctx context.Context, in *models.ExchangeRequest) (*models.Secret[models.Installation], error) {
	ip, _ := ctx.Value(addressKey{}).(string)
	installation, err := h.services.Exchange(ctx, in.Body)
	switch {
	case errors.Is(err, domain.ErrInvalid):
		h.strike(ip)
		return nil, problem(http.StatusBadRequest, "code_invalid", "The install code is wrong or already used")
	case errors.Is(err, domain.ErrExpired):
		return nil, problem(http.StatusGone, "code_expired", "The install code has expired, get a new one on the website")
	case err == nil:
		h.streaks.Remove(ip)
	}
	return secret(installation, err)
}

func (h *handlers) strike(ip string) {
	current, _ := h.streaks.Get(ip)
	h.streaks.Add(ip, streak{count: current.count + 1, last: time.Now()})
}

func (h *handlers) CreateInstallCode(ctx context.Context, _ *struct{}) (*models.Secret[models.Code], error) {
	return secret(h.services.CreateCode(ctx, viewer(ctx)))
}
