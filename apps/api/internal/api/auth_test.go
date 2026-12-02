package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/oauth2-proxy/mockoidc"

	"github.com/mspbots/tandem/apps/api/internal/clients"
	"github.com/mspbots/tandem/apps/api/internal/services"
)

func entra(t *testing.T) (http.Handler, *mockoidc.MockOIDC) {
	t.Helper()
	provider, err := mockoidc.Run()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = provider.Shutdown() })
	settings := provider.Config()
	identity := clients.Identity{Client: settings.ClientID, Secret: settings.ClientSecret, Issuer: settings.Issuer}
	client, err := clients.NewEntra(context.Background(), identity, "http://tandem.test/api/auth/callback")
	if err != nil {
		t.Fatal(err)
	}
	return server(services.Options{Store: roster(), Source: source{}, Provider: client}), provider
}

func signIn(t *testing.T, handler http.Handler, next string) *httptest.ResponseRecorder {
	t.Helper()
	start := get(handler, "/api/auth/login?next="+url.QueryEscape(next))
	if start.Code != http.StatusFound {
		t.Fatalf("login = %d %s", start.Code, start.Body)
	}
	authorize := start.Header().Get("Location")
	for _, want := range []string{"code_challenge_method=S256", "nonce=", "state=", "redirect_uri=http%3A%2F%2Ftandem.test%2Fapi%2Fauth%2Fcallback"} {
		if !strings.Contains(authorize, want) {
			t.Fatalf("authorize url %s lacks %s", authorize, want)
		}
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	answer, err := client.Get(authorize)
	if err != nil {
		t.Fatal(err)
	}
	answer.Body.Close()
	return get(handler, answer.Header.Get("Location"), start.Result().Cookies()...)
}

func cookieOf(response *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, item := range response.Result().Cookies() {
		if item.Name == name {
			return item
		}
	}
	return nil
}

func TestSignInStartsASession(t *testing.T) {
	handler, provider := entra(t)
	provider.QueueUser(&mockoidc.MockUser{Subject: "1", Email: "Jane@Example.com", EmailVerified: true})

	done := signIn(t, handler, "/admin/conversations")

	if done.Code != http.StatusFound || done.Header().Get("Location") != "/admin/conversations" {
		t.Fatalf("callback = %d %s %s", done.Code, done.Header().Get("Location"), done.Body)
	}
	started := cookieOf(done, session)
	if started == nil || !started.HttpOnly || started.SameSite != http.SameSiteLaxMode || started.MaxAge != 0 {
		t.Fatalf("session cookie = %+v", started)
	}
	if attempt := cookieOf(done, pending); attempt == nil || attempt.MaxAge >= 0 {
		t.Fatalf("login cookie = %+v", attempt)
	}
	if response := get(handler, "/api/admin/conversations?email=jane@example.com&period=day", started); response.Code != http.StatusOK {
		t.Fatalf("session = %d %s", response.Code, response.Body)
	}
}

func TestPeopleOutsideTheRosterSeeThePendingPage(t *testing.T) {
	handler, provider := entra(t)
	provider.QueueUser(&mockoidc.MockUser{Subject: "2", Email: "gone@example.com", EmailVerified: true})

	done := signIn(t, handler, "/")

	if done.Code != http.StatusFound || done.Header().Get("Location") != "/pending" || cookieOf(done, session) != nil {
		t.Fatalf("callback = %d %s", done.Code, done.Header().Get("Location"))
	}
}

func TestOpenRedirectsAreIgnored(t *testing.T) {
	handler, provider := entra(t)
	provider.QueueUser(&mockoidc.MockUser{Subject: "1", Email: "jane@example.com", EmailVerified: true})

	done := signIn(t, handler, "//evil.example.com")

	if done.Header().Get("Location") != "/" {
		t.Fatalf("location = %s", done.Header().Get("Location"))
	}
}

func TestCallbackRejectsAForeignState(t *testing.T) {
	handler, _ := entra(t)
	start := get(handler, "/api/auth/login")

	response := get(handler, "/api/auth/callback?code=x&state=forged", start.Result().Cookies()...)

	if response.Code != http.StatusBadRequest || problem(t, response) != "invalid_request" {
		t.Fatalf("callback = %d %s", response.Code, response.Body)
	}
}

func TestLogoutClearsTheSession(t *testing.T) {
	response := httptest.NewRecorder()

	server(services.Options{}).ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil))

	if cleared := cookieOf(response, session); response.Code != http.StatusNoContent || cleared == nil || cleared.MaxAge >= 0 {
		t.Fatalf("logout = %d, cookie = %+v", response.Code, cleared)
	}
}

func TestCrossSiteRequestsAreRefused(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	request.Header.Set("Sec-Fetch-Site", "cross-site")
	response := httptest.NewRecorder()

	server(services.Options{}).ServeHTTP(response, request)

	if response.Code != http.StatusForbidden || problem(t, response) != "forbidden" {
		t.Fatalf("logout = %d %s", response.Code, response.Body)
	}
}
