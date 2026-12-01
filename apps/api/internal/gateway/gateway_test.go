package gateway_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/mspbots/tandem/apps/api/internal/gateway"
	"github.com/mspbots/tandem/apps/api/internal/tokens"
)

const (
	token   = "tdm_0123456789abcdefghijABCDEFGHIJ0123456789"
	project = "Basic cGstbGYtcmVhbDpzay1sZi1yZWFs"
)

type verifier map[string]tokens.Holder

func (v verifier) Verify(_ context.Context, token, _ string) (tokens.Holder, error) {
	holder, ok := v[token]
	if !ok {
		return tokens.Holder{}, tokens.ErrInvalid
	}
	return holder, nil
}

type switches map[string]bool

func (s switches) Enabled(_ context.Context, namespace, key string) (bool, error) {
	if key != "content_upload" {
		return false, nil
	}
	enabled, ok := s[namespace]
	return enabled || !ok, nil
}

type received struct {
	method, path, authorization, public, cookie, body string
}

func setup(t *testing.T, policies switches) (*gateway.Gateway, *[]received, *httptest.Server) {
	t.Helper()
	var calls []received
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		calls = append(calls, received{r.Method, r.URL.Path, r.Header.Get("Authorization"), r.Header.Get("X-Langfuse-Public-Key"), r.Header.Get("Cookie"), string(body)})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprint(w, `{"ok":true}`)
	}))
	t.Cleanup(upstream.Close)
	target, _ := url.Parse(upstream.URL)
	holders := verifier{token: {ID: "token-1", Email: "user@example.com", Namespace: "rd/platform"}}
	return gateway.New(target, project, "pk-lf-real", holders, policies, slog.New(slog.DiscardHandler)), &calls, upstream
}

func send(handler http.Handler, method, path, body string, authorize bool) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if authorize {
		request.SetBasicAuth("tandem", token)
	}
	request.Header.Set("X-Langfuse-Public-Key", "tandem")
	request.Header.Set("Cookie", "tandem_session=secret")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func TestForwardsWithTheProjectKey(t *testing.T) {
	handler, calls, _ := setup(t, switches{})

	response := send(handler, http.MethodPost, "/lf/api/public/otel/v1/traces", "spans", true)

	if response.Code != http.StatusAccepted || response.Body.String() != `{"ok":true}` {
		t.Fatalf("response = %d %s", response.Code, response.Body)
	}
	if len(*calls) != 1 {
		t.Fatalf("calls = %v", *calls)
	}
	call := (*calls)[0]
	if call.path != "/api/public/otel/v1/traces" || call.authorization != project || call.public != "pk-lf-real" || call.cookie != "" || call.body != "spans" {
		t.Fatalf("upstream received %+v", call)
	}
}

func TestOnlyIngestionPathsAreForwarded(t *testing.T) {
	handler, calls, _ := setup(t, switches{})
	allowed := map[string]string{
		"/lf/api/public/media":        http.MethodPost,
		"/lf/api/public/media/m_1-a2": http.MethodPatch,
	}
	for path, method := range allowed {
		if response := send(handler, method, path, "{}", true); response.Code != http.StatusAccepted {
			t.Errorf("%s %s = %d", method, path, response.Code)
		}
	}
	for _, path := range []string{"/lf/api/public/v2/observations", "/lf/api/public/traces", "/lf/api/public/otel/v1/traces/../../projects"} {
		if response := send(handler, http.MethodGet, path, "", true); response.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d", path, response.Code)
		}
	}
	if len(*calls) != len(allowed) {
		t.Fatalf("calls = %v", *calls)
	}
}

func TestRejectsMissingAndInvalidTokens(t *testing.T) {
	handler, calls, _ := setup(t, switches{})

	missing := send(handler, http.MethodPost, "/lf/api/public/otel/v1/traces", "spans", false)

	request := httptest.NewRequest(http.MethodPost, "/lf/api/public/otel/v1/traces", strings.NewReader("spans"))
	request.SetBasicAuth("tandem", "tdm_revoked")
	invalid := httptest.NewRecorder()
	handler.ServeHTTP(invalid, request)

	for _, response := range []*httptest.ResponseRecorder{missing, invalid} {
		if response.Code != http.StatusUnauthorized || !strings.Contains(response.Body.String(), `"code":"invalid_token"`) {
			t.Fatalf("response = %d %s", response.Code, response.Body)
		}
	}
	if len(*calls) != 0 {
		t.Fatalf("calls = %v", *calls)
	}
}

func TestContentSwitchOffAcknowledgesWithoutForwarding(t *testing.T) {
	handler, calls, _ := setup(t, switches{"rd/platform": false})

	response := send(handler, http.MethodPost, "/lf/api/public/otel/v1/traces", "spans", true)

	if response.Code != http.StatusOK || response.Body.Len() != 0 || len(*calls) != 0 {
		t.Fatalf("response = %d %q, calls = %v", response.Code, response.Body, *calls)
	}
}

func TestLangfuseDownReturnsUnavailable(t *testing.T) {
	handler, _, upstream := setup(t, switches{})
	upstream.Close()

	response := send(handler, http.MethodPost, "/lf/api/public/otel/v1/traces", "spans", true)

	if response.Code != http.StatusServiceUnavailable || !strings.Contains(response.Body.String(), `"code":"unavailable"`) {
		t.Fatalf("response = %d %s", response.Code, response.Body)
	}
}

func TestRejectsLargeBodies(t *testing.T) {
	handler, calls, _ := setup(t, switches{})

	response := send(handler, http.MethodPost, "/lf/api/public/otel/v1/traces", strings.Repeat("x", 10<<20+1), true)

	if response.Code != http.StatusRequestEntityTooLarge || len(*calls) != 0 {
		t.Fatalf("response = %d, calls = %d", response.Code, len(*calls))
	}
}

func TestLimitsRequestsPerToken(t *testing.T) {
	handler, _, _ := setup(t, switches{})

	for range 120 {
		if response := send(handler, http.MethodPost, "/lf/api/public/otel/v1/traces", "spans", true); response.Code != http.StatusAccepted {
			t.Fatalf("status = %d before the limit", response.Code)
		}
	}
	response := send(handler, http.MethodPost, "/lf/api/public/otel/v1/traces", "spans", true)

	if response.Code != http.StatusTooManyRequests || response.Header().Get("Retry-After") == "" {
		t.Fatalf("response = %d, Retry-After = %q", response.Code, response.Header().Get("Retry-After"))
	}
}
