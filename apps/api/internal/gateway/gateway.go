package gateway

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/httprate"

	"github.com/mspbots/tandem/apps/api/internal/server"
	"github.com/mspbots/tandem/apps/api/internal/tokens"
)

const (
	Prefix  = "/lf"
	limit   = 10 << 20
	timeout = 30 * time.Second
	quota   = 120
)

var routes = []struct {
	method string
	path   *regexp.Regexp
}{
	{http.MethodPost, regexp.MustCompile(`^/api/public/otel/v1/traces$`)},
	{http.MethodPost, regexp.MustCompile(`^/api/public/media$`)},
	{http.MethodPatch, regexp.MustCompile(`^/api/public/media/[A-Za-z0-9_-]+$`)},
}

type Verifier interface {
	Verify(ctx context.Context, token, ip string) (tokens.Holder, error)
}

type Policies interface {
	Enabled(ctx context.Context, namespace, key string) (bool, error)
}

type Gateway struct {
	verifier Verifier
	policies Policies
	limiter  *httprate.RateLimiter
	proxy    *httputil.ReverseProxy
	log      *slog.Logger
}

func New(target *url.URL, authorization, public string, verifier Verifier, policies Policies, log *slog.Logger) *Gateway {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = timeout
	g := &Gateway{
		verifier: verifier,
		policies: policies,
		limiter:  httprate.NewRateLimiter(quota, time.Minute),
		log:      log,
	}
	g.proxy = &httputil.ReverseProxy{
		Transport: transport,
		Rewrite: func(request *httputil.ProxyRequest) {
			request.SetURL(target)
			request.Out.Header.Set("Authorization", authorization)
			request.Out.Header.Del("Cookie")
			if request.Out.Header.Get("X-Langfuse-Public-Key") != "" {
				request.Out.Header.Set("X-Langfuse-Public-Key", public)
			}
		},
		ErrorHandler: g.fail,
	}
	return g
}

func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, Prefix)
	if !allowed(r.Method, path) {
		server.Missing(w, r)
		return
	}
	if r.ContentLength > limit {
		server.Fail(w, http.StatusRequestEntityTooLarge, "payload_too_large", "request body is over 10 MB")
		return
	}
	_, token, ok := r.BasicAuth()
	if !ok {
		server.Fail(w, http.StatusUnauthorized, "invalid_token", "missing token")
		return
	}
	holder, err := g.verifier.Verify(r.Context(), token, server.Client(r))
	if errors.Is(err, tokens.ErrInvalid) {
		server.Fail(w, http.StatusUnauthorized, "invalid_token", "invalid or revoked token")
		return
	}
	if err != nil {
		g.unavailable(w, r, err)
		return
	}
	server.Tag(r.Context(), "token", holder.ID)
	if g.limiter.OnLimit(w, r, holder.ID) {
		server.Fail(w, http.StatusTooManyRequests, "rate_limited", "too many requests")
		return
	}
	enabled, err := g.policies.Enabled(r.Context(), holder.Namespace, "content_upload")
	if err != nil {
		g.unavailable(w, r, err)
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

func (g *Gateway) fail(w http.ResponseWriter, r *http.Request, err error) {
	var large *http.MaxBytesError
	if errors.As(err, &large) {
		server.Fail(w, http.StatusRequestEntityTooLarge, "payload_too_large", "request body is over 10 MB")
		return
	}
	g.unavailable(w, r, err)
}

func (g *Gateway) unavailable(w http.ResponseWriter, r *http.Request, err error) {
	g.log.WarnContext(r.Context(), "forward failed", "request", server.Request(r.Context()), "error", err)
	server.Fail(w, http.StatusServiceUnavailable, "unavailable", "temporarily unavailable")
}

func allowed(method, path string) bool {
	for _, route := range routes {
		if route.method == method && route.path.MatchString(path) {
			return true
		}
	}
	return false
}
