package server_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mspbots/tandem/apps/api/internal/server"
)

func TestWrapTagsAndLogsRequests(t *testing.T) {
	var logs bytes.Buffer
	handler := server.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		server.Tag(r.Context(), "token", "t-1")
		if server.Request(r.Context()) == "" {
			t.Error("request id missing from context")
		}
		server.JSON(w, http.StatusCreated, map[string]string{"ok": "yes"})
	}), slog.New(slog.NewJSONHandler(&logs, nil)))

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/v1/events?secret=1", strings.NewReader("{}")))

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d", response.Code)
	}
	id := response.Header().Get("X-Request-Id")
	if len(id) != 32 {
		t.Fatalf("request id = %q", id)
	}
	var line map[string]any
	if err := json.Unmarshal(logs.Bytes(), &line); err != nil {
		t.Fatalf("log line: %v", err)
	}
	if line["request"] != id || line["path"] != "/v1/events" || line["status"] != float64(http.StatusCreated) || line["token"] != "t-1" {
		t.Fatalf("log line = %v", line)
	}
	if strings.Contains(logs.String(), "secret") {
		t.Fatal("query string must not be logged")
	}
}

func TestWrapRecoversPanics(t *testing.T) {
	handler := server.Wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	}), slog.New(slog.DiscardHandler))

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))

	if response.Code != http.StatusInternalServerError || !strings.Contains(response.Body.String(), `"code":"internal"`) {
		t.Fatalf("response = %d %s", response.Code, response.Body)
	}
}

func TestMissingUsesTheErrorFormat(t *testing.T) {
	response := httptest.NewRecorder()
	server.Missing(response, httptest.NewRequest(http.MethodGet, "/nowhere", nil))

	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil || response.Code != http.StatusNotFound || body.Error.Code != "not_found" {
		t.Fatalf("response = %d %s", response.Code, response.Body)
	}
}

func TestClientPrefersTheForwardedAddress(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.RemoteAddr = "10.0.0.2:5000"
	if got := server.Client(request); got != "10.0.0.2" {
		t.Fatalf("client = %q", got)
	}
	request.Header.Set("X-Forwarded-For", "203.0.113.7, 10.0.0.2")
	if got := server.Client(request); got != "203.0.113.7" {
		t.Fatalf("client = %q", got)
	}
}
