package api

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/http/httputil"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/httprate"
	collector "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	common "go.opentelemetry.io/proto/otlp/common/v1"
	spans "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/services"
)

const (
	traces   = "/api/public/otel/v1/traces"
	identity = "user.id"
	prefix   = "/lf"
	timeout  = 30 * time.Second
	quota    = 120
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
	_, token, ok := r.BasicAuth()
	if !ok {
		refuse(w, http.StatusUnauthorized, "invalid_token", "Missing token")
		return
	}
	holder, err := g.services.Verify(r.Context(), domain.Credential{Secret: token, IP: address(r), Agent: r.UserAgent()})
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
	config, err := g.services.Config(r.Context(), holder)
	if err != nil {
		fail(w, r, err)
		return
	}
	exclusions := domain.Exclusions(config.Exclusions)
	if !config.Upload || exclusions.Everything() {
		w.WriteHeader(http.StatusOK)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), timeout)
	defer cancel()
	out := r.Clone(ctx)
	out.URL.Path = path
	out.URL.RawPath = ""
	if path != traces {
		g.proxy.ServeHTTP(w, out)
		return
	}
	var large *http.MaxBytesError
	request, textual, err := read(out)
	switch {
	case errors.As(err, &large):
		refuse(w, http.StatusRequestEntityTooLarge, "payload_too_large", "The request body is larger than 10 MB")
		return
	case err != nil:
		refuse(w, http.StatusBadRequest, "invalid_request", "The traces cannot be read as OTLP")
		return
	}
	sessions := stamp(request, holder.Member)
	withheld, err := g.services.Withheld(r.Context(), holder, exclusions, sessions)
	if err != nil {
		fail(w, r, err)
		return
	}
	sessions = withhold(request, sessions, withheld)
	if len(request.ResourceSpans) == 0 {
		w.WriteHeader(http.StatusOK)
		return
	}
	if err := write(out, request, textual); err != nil {
		fail(w, r, err)
		return
	}
	result := &outcome{ResponseWriter: w, status: http.StatusOK}
	g.proxy.ServeHTTP(result, out)
	if result.status >= http.StatusMultipleChoices {
		return
	}
	if err := g.services.Captured(r.Context(), holder, sessions); err != nil {
		tag(r.Context(), "error", err.Error())
	}
}

type outcome struct {
	http.ResponseWriter
	status int
}

func (o *outcome) WriteHeader(status int) {
	o.status = status
	o.ResponseWriter.WriteHeader(status)
}

func (o *outcome) Unwrap() http.ResponseWriter {
	return o.ResponseWriter
}

func read(r *http.Request) (*collector.ExportTraceServiceRequest, bool, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, false, err
	}
	if strings.EqualFold(strings.TrimSpace(r.Header.Get("Content-Encoding")), "gzip") {
		reader, err := gzip.NewReader(bytes.NewReader(body))
		if err != nil {
			return nil, false, err
		}
		if body, err = io.ReadAll(io.LimitReader(reader, limit+1)); err != nil {
			return nil, false, err
		}
		if len(body) > limit {
			return nil, false, &http.MaxBytesError{Limit: limit}
		}
		r.Header.Del("Content-Encoding")
	}
	kind, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	textual := kind == "application/json"
	request := &collector.ExportTraceServiceRequest{}
	if textual {
		err = protojson.Unmarshal(body, request)
	} else {
		err = proto.Unmarshal(body, request)
	}
	return request, textual, err
}

func stamp(request *collector.ExportTraceServiceRequest, member string) []string {
	var sessions []string
	owner := &common.KeyValue{Key: identity, Value: &common.AnyValue{Value: &common.AnyValue_StringValue{StringValue: member}}}
	foreign := func(attribute *common.KeyValue) bool {
		return attribute.Key == identity || attribute.Key == "langfuse.user.id"
	}
	for _, resource := range request.ResourceSpans {
		if resource.Resource != nil {
			resource.Resource.Attributes = slices.DeleteFunc(resource.Resource.Attributes, foreign)
		}
		for _, scope := range resource.ScopeSpans {
			for _, span := range scope.Spans {
				span.Attributes = append(slices.DeleteFunc(span.Attributes, foreign), owner)
				if value := session(span); value != "" && !slices.Contains(sessions, value) {
					sessions = append(sessions, value)
				}
			}
		}
	}
	return sessions
}

func session(span *spans.Span) string {
	for _, attribute := range span.Attributes {
		if value := attribute.GetValue().GetStringValue(); (attribute.Key == "session.id" || attribute.Key == "langfuse.session.id") && value != "" {
			return value
		}
	}
	return ""
}

func withhold(request *collector.ExportTraceServiceRequest, sessions, withheld []string) []string {
	if len(withheld) == 0 {
		return sessions
	}
	for _, resource := range request.ResourceSpans {
		for _, scope := range resource.ScopeSpans {
			scope.Spans = slices.DeleteFunc(scope.Spans, func(span *spans.Span) bool { return slices.Contains(withheld, session(span)) })
		}
		resource.ScopeSpans = slices.DeleteFunc(resource.ScopeSpans, func(scope *spans.ScopeSpans) bool { return len(scope.Spans) == 0 })
	}
	request.ResourceSpans = slices.DeleteFunc(request.ResourceSpans, func(resource *spans.ResourceSpans) bool { return len(resource.ScopeSpans) == 0 })
	return slices.DeleteFunc(sessions, func(value string) bool { return slices.Contains(withheld, value) })
}

func write(r *http.Request, request *collector.ExportTraceServiceRequest, textual bool) error {
	var body []byte
	var err error
	if textual {
		body, err = protojson.Marshal(request)
	} else {
		body, err = proto.Marshal(request)
	}
	if err != nil {
		return err
	}
	r.Body, r.ContentLength = io.NopCloser(bytes.NewReader(body)), int64(len(body))
	r.Header.Del("Content-Length")
	return nil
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
