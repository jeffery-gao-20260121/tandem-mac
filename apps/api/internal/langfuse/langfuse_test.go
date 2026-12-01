package langfuse_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/mspbots/tandem/apps/api/internal/langfuse"
)

func TestObservationsFollowsTheCursor(t *testing.T) {
	var queries []url.Values
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/public/v2/observations" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if user, secret, ok := r.BasicAuth(); !ok || user != "pk-lf-1" || secret != "sk-lf-1" {
			t.Errorf("authorization = %q", r.Header.Get("Authorization"))
		}
		queries = append(queries, r.URL.Query())
		switch r.URL.Query().Get("cursor") {
		case "":
			fmt.Fprint(w, `{"data":[{"id":"o1","traceId":"t1","type":"SPAN","startTime":"2026-11-30T09:00:00.000Z","endTime":null,"input":"{\"role\":\"user\",\"content\":\"hi\"}","metadata":{"project":"tandem"},"usageDetails":{"input":3}}],"meta":{"cursor":"c1"}}`)
		case "c1":
			fmt.Fprint(w, `{"data":[],"meta":{"cursor":"c2","comment":"empty page"}}`)
		default:
			fmt.Fprint(w, `{"data":[{"id":"o2","traceId":"t1","type":"TOOL","startTime":"2026-11-30T09:00:01Z"}],"meta":{}}`)
		}
	}))
	defer upstream.Close()
	client, err := langfuse.New(upstream.URL+"/", "pk-lf-1", "sk-lf-1", upstream.Client())
	if err != nil {
		t.Fatal(err)
	}
	from := time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC)

	rows, err := client.Observations(context.Background(), langfuse.Query{
		From:   from,
		To:     from.Add(7 * 24 * time.Hour),
		User:   "user@example.com",
		Root:   true,
		Fields: []string{"core", "io"},
		Expand: []string{"project"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(rows) != 2 || rows[0].ID != "o1" || rows[1].Type != "TOOL" || rows[0].Metadata["project"] != "tandem" || rows[0].Usage["input"] != 3 || rows[0].End != nil {
		t.Fatalf("rows = %+v", rows)
	}
	first := queries[0]
	for key, want := range map[string]string{
		"fromStartTime":     "2026-11-24T00:00:00Z",
		"toStartTime":       "2026-12-01T00:00:00Z",
		"userId":            "user@example.com",
		"isRootObservation": "true",
		"fields":            "core,io",
		"expandMetadata":    "project",
		"limit":             "1000",
	} {
		if got := first.Get(key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
	if len(queries) != 3 || queries[2].Get("cursor") != "c2" || queries[2].Get("userId") != "user@example.com" {
		t.Fatalf("queries = %v", queries)
	}
}

func TestErrorsCarryTheStatus(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"message":"Invalid credentials"}`, http.StatusUnauthorized)
	}))
	defer upstream.Close()
	client, _ := langfuse.New(upstream.URL, "pk", "sk", upstream.Client())

	_, err := client.Observations(context.Background(), langfuse.Query{From: time.Now().Add(-time.Hour), To: time.Now()})

	var failure *langfuse.Error
	if !errors.As(err, &failure) || failure.Status != http.StatusUnauthorized {
		t.Fatalf("error = %v", err)
	}
}

func TestHealthReturnsTheVersion(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/public/health" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `{"status":"OK","version":"4.80.1"}`)
	}))
	defer upstream.Close()
	client, _ := langfuse.New(upstream.URL, "pk", "sk", upstream.Client())

	version, err := client.Health(context.Background())

	if err != nil || version != "4.80.1" {
		t.Fatalf("health = %q, %v", version, err)
	}
}

func TestNewRejectsRelativeAddresses(t *testing.T) {
	if _, err := langfuse.New("langfuse.internal", "pk", "sk", http.DefaultClient); err == nil {
		t.Fatal("expected an error")
	}
}
