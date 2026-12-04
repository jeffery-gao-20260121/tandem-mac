package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/services"
)

type provider struct{ domain.Provider }

func (provider) Authorize(context.Context, domain.Attempt) (string, error) {
	return "https://login.example.com/authorize", nil
}

func serve(t *testing.T, identity domain.Provider) http.Handler {
	t.Helper()
	log := slog.New(slog.DiscardHandler)
	origin := "http://localhost:39300"
	s := services.New(services.Options{Provider: identity, Password: strings.Repeat("p", 12), Origin: origin, Log: log})
	return New(Options{Services: s, Secret: strings.Repeat("s", 32), Upstream: Upstream{URL: &url.URL{Scheme: "http", Host: "langfuse.example.com"}}, Origin: origin, Log: log}).Handler
}

func get(t *testing.T, handler http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
	return response
}

func methods(t *testing.T, handler http.Handler) []string {
	t.Helper()
	var listed models.Methods
	if err := json.Unmarshal(get(t, handler, "/api/auth/methods").Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	return listed.Methods
}

func TestWithoutOIDC(t *testing.T) {
	handler := serve(t, nil)
	for _, path := range []string{"/api/auth/login?next=/device", "/api/auth/callback?code=code&state=state"} {
		response := get(t, handler, path)
		var failure models.Failure
		if err := json.Unmarshal(response.Body.Bytes(), &failure); err != nil || response.Code != http.StatusNotFound || failure.Problem.Code != "not_found" {
			t.Errorf("%s: %d %s", path, response.Code, response.Body)
		}
	}
	if listed := methods(t, handler); !slices.Equal(listed, []string{"password"}) {
		t.Errorf("methods %v", listed)
	}
}

func TestWithOIDC(t *testing.T) {
	handler := serve(t, provider{})
	response := get(t, handler, "/api/auth/login")
	if response.Code != http.StatusFound || response.Header().Get("Location") != "https://login.example.com/authorize" {
		t.Errorf("login: %d %s", response.Code, response.Header().Get("Location"))
	}
	if listed := methods(t, handler); !slices.Equal(listed, []string{"oidc", "password"}) {
		t.Errorf("methods %v", listed)
	}
}
