package auth_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/oauth2-proxy/mockoidc"

	"github.com/mspbots/tandem/apps/api/internal/auth"
	"github.com/mspbots/tandem/apps/api/internal/config"
	"github.com/mspbots/tandem/apps/api/internal/namespaces"
)

type directory map[string]namespaces.Person

func (d directory) Person(_ context.Context, email string) (namespaces.Person, error) {
	person, ok := d[email]
	if !ok {
		return namespaces.Person{}, namespaces.ErrMissing
	}
	return person, nil
}

func setup(t *testing.T, people directory) (*auth.Auth, *mockoidc.MockOIDC) {
	t.Helper()
	provider, err := mockoidc.Run()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = provider.Shutdown() })
	settings := provider.Config()
	login, err := auth.New(context.Background(), config.Entra{Client: settings.ClientID, Secret: settings.ClientSecret, Issuer: settings.Issuer}, "http://tandem.test", strings.Repeat("s", 32), people)
	if err != nil {
		t.Fatal(err)
	}
	return login, provider
}

func signIn(t *testing.T, login *auth.Auth, next string) *httptest.ResponseRecorder {
	t.Helper()
	start := httptest.NewRecorder()
	login.Login(start, httptest.NewRequest(http.MethodGet, "/api/auth/login?next="+url.QueryEscape(next), nil))
	if start.Code != http.StatusFound {
		t.Fatalf("login = %d", start.Code)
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
	request := httptest.NewRequest(http.MethodGet, answer.Header.Get("Location"), nil)
	for _, cookie := range start.Result().Cookies() {
		request.AddCookie(cookie)
	}
	done := httptest.NewRecorder()
	login.Callback(done, request)
	return done
}

func cookie(response *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, item := range response.Result().Cookies() {
		if item.Name == name {
			return item
		}
	}
	return nil
}

func TestSignInStartsASession(t *testing.T) {
	login, provider := setup(t, directory{"jane@example.com": {Email: "jane@example.com", Active: true}})
	provider.QueueUser(&mockoidc.MockUser{Subject: "1", Email: "Jane@Example.com", EmailVerified: true})

	done := signIn(t, login, "/admin/conversations")

	if done.Code != http.StatusFound || done.Header().Get("Location") != "/admin/conversations" {
		t.Fatalf("callback = %d %s %s", done.Code, done.Header().Get("Location"), done.Body)
	}
	session := cookie(done, "tandem_session")
	if session == nil || !session.HttpOnly || session.SameSite != http.SameSiteLaxMode || session.MaxAge != 0 {
		t.Fatalf("session cookie = %+v", session)
	}
	var viewer string
	protected := login.Require(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		viewer = auth.Viewer(r.Context())
	}))
	request := httptest.NewRequest(http.MethodGet, "/api/admin/conversations", nil)
	request.AddCookie(session)
	response := httptest.NewRecorder()
	protected.ServeHTTP(response, request)
	if response.Code != http.StatusOK || viewer != "jane@example.com" {
		t.Fatalf("require = %d, viewer = %q", response.Code, viewer)
	}
}

func TestPeopleOutsideTheRosterSeeThePendingPage(t *testing.T) {
	login, provider := setup(t, directory{"gone@example.com": {Email: "gone@example.com", Active: false}})
	provider.QueueUser(&mockoidc.MockUser{Subject: "2", Email: "gone@example.com", EmailVerified: true})

	done := signIn(t, login, "/")

	if done.Code != http.StatusFound || done.Header().Get("Location") != "/pending" || cookie(done, "tandem_session") != nil {
		t.Fatalf("callback = %d %s", done.Code, done.Header().Get("Location"))
	}
}

func TestOpenRedirectsAreIgnored(t *testing.T) {
	login, provider := setup(t, directory{"jane@example.com": {Email: "jane@example.com", Active: true}})
	provider.QueueUser(&mockoidc.MockUser{Subject: "1", Email: "jane@example.com", EmailVerified: true})

	done := signIn(t, login, "//evil.example.com")

	if done.Header().Get("Location") != "/" {
		t.Fatalf("location = %s", done.Header().Get("Location"))
	}
}

func TestCallbackRejectsAForeignState(t *testing.T) {
	login, _ := setup(t, directory{})
	start := httptest.NewRecorder()
	login.Login(start, httptest.NewRequest(http.MethodGet, "/api/auth/login", nil))
	request := httptest.NewRequest(http.MethodGet, "/api/auth/callback?code=x&state=forged", nil)
	for _, item := range start.Result().Cookies() {
		request.AddCookie(item)
	}

	response := httptest.NewRecorder()
	login.Callback(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("callback = %d", response.Code)
	}
}

func TestRequireRejectsMissingAndForgedSessions(t *testing.T) {
	login, _ := setup(t, directory{})
	protected := login.Require(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("handler must not run")
	}))
	for _, value := range []string{"", "forged"} {
		request := httptest.NewRequest(http.MethodGet, "/api/admin/conversations", nil)
		if value != "" {
			request.AddCookie(&http.Cookie{Name: "tandem_session", Value: value})
		}
		response := httptest.NewRecorder()
		protected.ServeHTTP(response, request)
		if response.Code != http.StatusUnauthorized || !strings.Contains(response.Body.String(), `"code":"unauthenticated"`) {
			t.Fatalf("require = %d %s", response.Code, response.Body)
		}
	}
}

func TestLogoutClearsTheSession(t *testing.T) {
	login, _ := setup(t, directory{})
	response := httptest.NewRecorder()

	login.Logout(response, httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil))

	if session := cookie(response, "tandem_session"); response.Code != http.StatusNoContent || session == nil || session.MaxAge >= 0 {
		t.Fatalf("logout = %d, cookie = %+v", response.Code, session)
	}
}

func TestShortSecretsAreRejected(t *testing.T) {
	if _, err := auth.New(context.Background(), config.Entra{}, "http://tandem.test", "short", directory{}); err == nil {
		t.Fatal("expected an error")
	}
}
