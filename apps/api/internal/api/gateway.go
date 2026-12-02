package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httputil"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/httprate"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/services"
)

const (
	prefix  = "/lf"
	limit   = 10 << 20
	timeout = 30 * time.Second
	quota   = 120
)

var passages = []struct {
	method string
	path   *regexp.Regexp
}{
	{http.MethodPost, regexp.MustCompile(`^/api/public/otel/v1/traces$`)},
	{http.MethodPost, regexp.MustCompile(`^/api/public/media$`)},
	{http.MethodPatch, regexp.MustCompile(`^/api/public/media/[A-Za-z0-9_-]+$`)},
}

type gateway struct {
	services *services.Services
	limiter  *httprate.RateLimiter
	proxy    *httputil.ReverseProxy
}

func forward(upstream Upstream, s *services.Services) *gateway {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = timeout
	return &gateway{
		services: s,
		limiter:  httprate.NewRateLimiter(quota, time.Minute),
		proxy: &httputil.ReverseProxy{
			Transport: transport,
			Rewrite: func(request *httputil.ProxyRequest) {
				request.SetURL(upstream.URL)
				request.Out.Header.Set("Authorization", upstream.Authorization)
				request.Out.Header.Del("Cookie")
				if request.Out.Header.Get("X-Langfuse-Public-Key") != "" {
					request.Out.Header.Set("X-Langfuse-Public-Key", upstream.Public)
				}
			},
			ErrorHandler: fail,
		},
	}
}

func (g *gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, prefix)
	if !allowed(r.Method, path) {
		missing(w, r)
		return
	}
	if r.ContentLength > limit {
		refuse(w, http.StatusRequestEntityTooLarge, "payload_too_large", "The request body is larger than 10 MB")
		return
	}
	_, token, ok := r.BasicAuth()
	if !ok {
		refuse(w, http.StatusUnauthorized, "invalid_token", "Missing token")
		return
	}
	holder, err := g.services.Verify(r.Context(), token, address(r))
	if errors.Is(err, domain.ErrInvalid) {
		refuse(w, http.StatusUnauthorized, "invalid_token", "The token is invalid or revoked")
		return
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	tag(r.Context(), "token", holder.ID)
	if g.limiter.OnLimit(w, r, holder.ID) {
		refuse(w, http.StatusTooManyRequests, "rate_limited", "Too many requests")
		return
	}
	enabled, err := g.services.Enabled(r.Context(), holder.Namespace, "content_upload")
	if err != nil {
		fail(w, r, err)
		return
	}
	if !enabled {
		w.WriteHeader(http.StatusOK)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), timeout)
	defer cancel()
	out := r.Clone(ctx)
	out.URL.Path = path
	out.URL.RawPath = ""
	out.Body = http.MaxBytesReader(w, r.Body, limit)
	g.proxy.ServeHTTP(w, out)
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	var large *http.MaxBytesError
	if errors.As(err, &large) {
		refuse(w, http.StatusRequestEntityTooLarge, "payload_too_large", "The request body is larger than 10 MB")
		return
	}
	tag(r.Context(), "error", err.Error())
	refuse(w, http.StatusServiceUnavailable, "unavailable", unavailable)
}

func allowed(method, path string) bool {
	for _, passage := range passages {
		if passage.method == method && passage.path.MatchString(path) {
			return true
		}
	}
	return false
}
