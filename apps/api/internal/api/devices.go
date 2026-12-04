package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
)

const (
	guardQuota  = 10
	deviceQuota = 120
	strikes     = 5
	lockout     = 15 * time.Minute
)

type streak struct {
	count int
	last  time.Time
}

type addressKey struct{}

var form = huma.Format{
	Marshal: func(io.Writer, any) error {
		return errors.New("responses are JSON")
	},
	Unmarshal: func(data []byte, v any) error {
		values, err := url.ParseQuery(string(data))
		if err != nil {
			return err
		}
		fields := map[string]string{}
		for name := range values {
			fields[name] = values.Get(name)
		}
		encoded, err := json.Marshal(fields)
		if err != nil {
			return err
		}
		return json.Unmarshal(encoded, v)
	},
}

func (h *handlers) guarded(api huma.API) huma.API {
	group := huma.NewGroup(api)
	group.UseMiddleware(h.gate)
	return group
}

func (h *handlers) gate(ctx huma.Context, next func(huma.Context)) {
	request, w := humago.Unwrap(ctx)
	ip := address(request)
	if h.barred(w, ip) {
		return
	}
	if h.guard.OnLimit(w, request, ip) {
		refuse(w, http.StatusTooManyRequests, "rate_limited", "Too many requests")
		return
	}
	next(huma.WithValue(ctx, addressKey{}, ip))
}

func (h *handlers) barred(w http.ResponseWriter, holder string) bool {
	current, found := h.streaks.Get(holder)
	if !found || current.count < strikes {
		return false
	}
	wait := lockout - time.Since(current.last)
	if wait <= 0 {
		return false
	}
	w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
	refuse(w, http.StatusTooManyRequests, "rate_limited", "Too many failed attempts, try again later")
	return true
}

func (h *handlers) strike(holder string) {
	current, _ := h.streaks.Get(holder)
	h.streaks.Add(holder, streak{count: current.count + 1, last: time.Now()})
}

func (h *handlers) confirming(api huma.API) huma.API {
	group := huma.NewGroup(api)
	group.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		_, w := humago.Unwrap(ctx)
		if !h.barred(w, viewer(ctx.Context()).Member) {
			next(ctx)
		}
	})
	return group
}

func (h *handlers) polling(api huma.API) huma.API {
	group := huma.NewGroup(api)
	group.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		request, w := humago.Unwrap(ctx)
		if h.devices.OnLimit(w, request, address(request)) {
			refuse(w, http.StatusTooManyRequests, "rate_limited", "Too many requests")
			return
		}
		next(ctx)
	})
	return group
}

func (h *handlers) Authorize(ctx context.Context, in *models.DeviceRequest) (*models.Secret[models.Authorization], error) {
	authorization, err := h.services.Authorize(ctx, in.Body)
	if err != nil {
		return nil, refused(err)
	}
	return secret(authorization, nil)
}

func (h *handlers) Token(ctx context.Context, in *models.TokenRequest) (*models.Secret[models.Grant], error) {
	grant, err := h.services.Token(ctx, in.Body)
	if err != nil {
		return nil, refused(err)
	}
	return secret(grant, nil)
}

func (h *handlers) CreateAuthorization(ctx context.Context, in *models.Request[models.AuthorizationInput]) (*models.Secret[models.Callback], error) {
	return secret(h.services.Consent(ctx, viewer(ctx), in.Body))
}

func (h *handlers) GetDevice(ctx context.Context, in *models.DeviceQuery) (*models.Output[models.Device], error) {
	device, err := h.services.Device(ctx, viewer(ctx), *in)
	h.count(ctx, err)
	return respond(device, err)
}

func (h *handlers) DecideDevice(ctx context.Context, in *models.DecisionRequest) (*struct{}, error) {
	err := h.services.Decide(ctx, viewer(ctx), in.Body)
	h.count(ctx, err)
	return nil, err
}

func (h *handlers) count(ctx context.Context, err error) {
	member := viewer(ctx).Member
	switch {
	case errors.Is(err, domain.ErrMissing):
		h.strike(member)
	case err == nil:
		h.streaks.Remove(member)
	}
}

func refused(err error) error {
	var refusal domain.Refusal
	if errors.As(err, &refusal) {
		return &models.Refusal{Status: http.StatusBadRequest, Code: refusal.Code, Description: refusal.Message}
	}
	return err
}
