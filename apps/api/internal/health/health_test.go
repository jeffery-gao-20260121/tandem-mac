package health_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mspbots/tandem/apps/api/internal/health"
)

type pinger struct{ err error }

func (p pinger) Ping(context.Context) error { return p.err }

type checker struct{ err error }

func (c checker) Health(context.Context) (string, error) { return "4.80.1", c.err }

func TestHealth(t *testing.T) {
	cases := []struct {
		name   string
		db     error
		lf     error
		status int
		body   string
	}{
		{"ok", nil, nil, http.StatusOK, `{"db":"ok","langfuse":"ok","status":"ok","version":"1.0.0"}`},
		{"langfuse down", nil, errors.New("down"), http.StatusServiceUnavailable, `{"db":"ok","langfuse":"error","status":"degraded","version":"1.0.0"}`},
		{"database down", errors.New("down"), nil, http.StatusServiceUnavailable, `{"db":"error","langfuse":"ok","status":"degraded","version":"1.0.0"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			health.Handler(pinger{c.db}, checker{c.lf}, "1.0.0")(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))

			if response.Code != c.status || strings.TrimSpace(response.Body.String()) != c.body {
				t.Fatalf("response = %d %s", response.Code, response.Body)
			}
		})
	}
}
