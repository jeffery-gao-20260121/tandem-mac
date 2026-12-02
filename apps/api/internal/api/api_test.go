package api

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
	"github.com/mspbots/tandem/apps/api/internal/services"
)

var secret = strings.Repeat("s", 32)

type store struct {
	schemas.Querier
	people   map[string]schemas.PersonRow
	admins   map[string]string
	holders  map[string]schemas.HolderRow
	switches map[string]bool
}

func (s *store) Person(_ context.Context, email string) (schemas.PersonRow, error) {
	row, ok := s.people[email]
	if !ok {
		return row, pgx.ErrNoRows
	}
	return row, nil
}

func (s *store) Allowed(_ context.Context, p schemas.AllowedParams) (bool, error) {
	return p.Role == schemas.RoleAdmin && s.admins[p.Viewer] == p.Namespace, nil
}

func (s *store) Record(context.Context, schemas.RecordParams) error {
	return nil
}

func (s *store) Holder(_ context.Context, hash []byte) (schemas.HolderRow, error) {
	row, ok := s.holders[hex.EncodeToString(hash)]
	if !ok {
		return row, pgx.ErrNoRows
	}
	return row, nil
}

func (s *store) Touch(context.Context, schemas.TouchParams) error {
	return nil
}

func (s *store) Policy(_ context.Context, p schemas.PolicyParams) ([]byte, error) {
	enabled, ok := s.switches[p.Namespace]
	if !ok || p.Key != "content_upload" {
		return nil, pgx.ErrNoRows
	}
	return json.Marshal(enabled)
}

type source struct {
	err error
}

func (s source) Observations(context.Context, domain.Query) ([]domain.Observation, error) {
	return nil, s.err
}

func (s source) Health(context.Context) (string, error) {
	return "4.80.1", s.err
}

func roster() *store {
	return &store{
		people: map[string]schemas.PersonRow{
			"jane@example.com": {Email: "jane@example.com", Name: "Jane", Namespace: "rd", Active: true},
			"lead@example.com": {Email: "lead@example.com", Name: "Lead", Namespace: "sales", Active: true},
			"gone@example.com": {Email: "gone@example.com", Name: "Gone", Namespace: "rd", Active: false},
		},
		admins: map[string]string{"jane@example.com": "rd"},
	}
}

func server(o services.Options) http.Handler {
	o.Log = slog.New(slog.DiscardHandler)
	return New(Options{Services: services.New(o), Secret: secret, Log: slog.New(slog.DiscardHandler)}).Handler
}

func signed(t *testing.T, email string) *http.Cookie {
	t.Helper()
	value, err := seal(secret).sessions.Encode(session, email)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Cookie{Name: session, Value: value}
}

func get(handler http.Handler, target string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, target, nil)
	for _, item := range cookies {
		request.AddCookie(item)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func problem(t *testing.T, response *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil || body.Error.Message == "" {
		t.Fatalf("body %s: %v", response.Body, err)
	}
	return body.Error.Code
}

func TestWrapTagsAndLogsRequests(t *testing.T) {
	var logs bytes.Buffer
	handler := wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tag(r.Context(), "token", "t-1")
		w.WriteHeader(http.StatusCreated)
	}), slog.New(slog.NewJSONHandler(&logs, nil)))

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/v1/events?secret=1", strings.NewReader("{}")))

	id := response.Header().Get("X-Request-Id")
	if response.Code != http.StatusCreated || len(id) != 32 {
		t.Fatalf("response = %d, request id = %q", response.Code, id)
	}
	var line map[string]any
	if err := json.Unmarshal(logs.Bytes(), &line); err != nil {
		t.Fatalf("log line: %v", err)
	}
	if line["request"] != id || line["path"] != "/v1/events" || line["status"] != float64(http.StatusCreated) || line["token"] != "t-1" || line["level"] != "INFO" {
		t.Fatalf("log line = %v", line)
	}
	if strings.Contains(logs.String(), "secret") {
		t.Fatal("query string must not be logged")
	}
}

func TestWrapRecoversPanics(t *testing.T) {
	handler := wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	}), slog.New(slog.DiscardHandler))

	response := get(handler, "/")

	if response.Code != http.StatusInternalServerError || problem(t, response) != "internal" {
		t.Fatalf("response = %d %s", response.Code, response.Body)
	}
}

func TestUnknownPathsUseTheErrorFormat(t *testing.T) {
	response := get(server(services.Options{}), "/nowhere")

	if response.Code != http.StatusNotFound || problem(t, response) != "not_found" {
		t.Fatalf("response = %d %s", response.Code, response.Body)
	}
}

func TestAddressPrefersTheForwardedAddress(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.RemoteAddr = "10.0.0.2:5000"
	if got := address(request); got != "10.0.0.2" {
		t.Fatalf("address = %q", got)
	}
	request.Header.Set("X-Forwarded-For", "203.0.113.7, 10.0.0.2")
	if got := address(request); got != "203.0.113.7" {
		t.Fatalf("address = %q", got)
	}
}

func TestHealth(t *testing.T) {
	down := errors.New("down")
	cases := []struct {
		name     string
		database error
		langfuse error
		status   int
		body     string
	}{
		{"ok", nil, nil, http.StatusOK, `{"status":"ok","db":"ok","langfuse":"ok","version":"1.0.0"}`},
		{"langfuse down", nil, down, http.StatusServiceUnavailable, `{"status":"degraded","db":"ok","langfuse":"error","version":"1.0.0"}`},
		{"database down", down, nil, http.StatusServiceUnavailable, `{"status":"degraded","db":"error","langfuse":"ok","version":"1.0.0"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ping := func(context.Context) error { return c.database }
			response := get(server(services.Options{Source: source{c.langfuse}, Ping: ping, Version: "1.0.0"}), "/healthz")

			if response.Code != c.status || strings.TrimSpace(response.Body.String()) != c.body {
				t.Fatalf("response = %d %s", response.Code, response.Body)
			}
		})
	}
}

func TestConversationsNeedAnActiveSession(t *testing.T) {
	handler := server(services.Options{Store: roster(), Source: source{}})
	cases := map[string][]*http.Cookie{
		"missing": nil,
		"forged":  {{Name: session, Value: "forged"}},
		"stopped": {signed(t, "gone@example.com")},
	}
	for name, cookies := range cases {
		response := get(handler, "/api/admin/conversations?email=jane@example.com&period=week", cookies...)
		if response.Code != http.StatusUnauthorized || problem(t, response) != "unauthenticated" {
			t.Errorf("%s: response = %d %s", name, response.Code, response.Body)
		}
	}
}

func TestConversationsCheckTheInput(t *testing.T) {
	handler := server(services.Options{Store: roster(), Source: source{}})
	jane := signed(t, "jane@example.com")
	cases := map[string]string{
		"/api/admin/conversations?email=jane@example.com&period=year":   "invalid_request",
		"/api/admin/conversations?period=week":                          "invalid_request",
		"/api/admin/conversations/s1/turns/0/thinking":                  "invalid_request",
		"/api/admin/conversations?email=nobody@example.com&period=week": "not_found",
		"/api/admin/conversations?email=lead@example.com&period=week":   "forbidden",
	}
	for target, want := range cases {
		if response := get(handler, target, jane); problem(t, response) != want {
			t.Errorf("%s = %d %s", target, response.Code, response.Body)
		}
	}
	response := get(handler, "/api/admin/conversations?email=Jane@Example.com&period=week", jane)
	if response.Code != http.StatusOK || strings.TrimSpace(response.Body.String()) != "[]" {
		t.Fatalf("response = %d %s", response.Code, response.Body)
	}
}

func TestUnavailableDependencies(t *testing.T) {
	handler := server(services.Options{Store: roster(), Source: source{errors.New("down")}})

	response := get(handler, "/api/admin/conversations/s1", signed(t, "jane@example.com"))

	if response.Code != http.StatusServiceUnavailable || problem(t, response) != "unavailable" {
		t.Fatalf("response = %d %s", response.Code, response.Body)
	}
}
