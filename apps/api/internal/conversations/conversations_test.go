package conversations

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mspbots/tandem/apps/api/internal/auth"
	"github.com/mspbots/tandem/apps/api/internal/langfuse"
	"github.com/mspbots/tandem/apps/api/internal/namespaces"
)

var now = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

type source struct {
	rows    func(langfuse.Query) []langfuse.Observation
	queries []langfuse.Query
}

func (s *source) Observations(_ context.Context, q langfuse.Query) ([]langfuse.Observation, error) {
	s.queries = append(s.queries, q)
	return s.rows(q), nil
}

type directory struct {
	people map[string]namespaces.Person
	admins map[string]string
}

func (d directory) Person(_ context.Context, email string) (namespaces.Person, error) {
	person, ok := d.people[email]
	if !ok {
		return namespaces.Person{}, namespaces.ErrMissing
	}
	return person, nil
}

func (d directory) Allowed(_ context.Context, viewer, role, namespace string) (bool, error) {
	return role == "admin" && d.admins[viewer] == namespace, nil
}

type recorder struct {
	records []map[string]any
	err     error
}

func (r *recorder) Record(_ context.Context, actor, action, target string, detail map[string]any) error {
	if r.err != nil {
		return r.err
	}
	r.records = append(r.records, map[string]any{"actor": actor, "action": action, "target": target, "detail": detail})
	return nil
}

func at(minute int) time.Time {
	return now.Add(-24*time.Hour + time.Duration(minute)*time.Minute)
}

func raw(value any) json.RawMessage {
	encoded, _ := json.Marshal(value)
	quoted, _ := json.Marshal(string(encoded))
	return quoted
}

func fixture() (*Service, *source, *recorder) {
	end := at(5)
	rows := func(q langfuse.Query) []langfuse.Observation {
		switch {
		case q.User != "" && q.Root:
			return []langfuse.Observation{
				{ID: "r2", Trace: "t2", Session: "s1", Start: at(10), Metadata: map[string]any{"project": "tandem"}},
				{ID: "r1", Trace: "t1", Session: "s1", Start: at(0), End: &end, Metadata: map[string]any{"project": "tandem"}},
				{ID: "r3", Trace: "t3", Session: "s2", Start: at(60)},
			}
		case q.User != "" && q.Type == "GENERATION":
			return []langfuse.Observation{
				{Session: "s1", Usage: map[string]int64{"input": 100, "output": 20, "total": 120}},
				{Session: "s1", Usage: map[string]int64{"input": 5, "output": 5}},
				{Session: "s2", Usage: map[string]int64{"total": 7}},
			}
		case q.Session == "s1" && q.Root:
			return []langfuse.Observation{
				{ID: "r2", Trace: "t2", User: "user@example.com", Start: at(10), Level: "WARNING", Metadata: map[string]any{"turn_number": "2", "project": "tandem"}, Input: raw(map[string]any{"role": "user", "content": "Run the tests"}), Output: raw(map[string]any{"role": "assistant", "content": "Stopped"})},
				{ID: "r1", Trace: "t1", User: "user@example.com", Start: at(0), End: &end, Metadata: map[string]any{"turn_number": float64(1), "project": "tandem"}, Input: raw(map[string]any{"role": "user", "content": []any{"Fix the invoice", map[string]any{"type": "image"}}}), Output: raw(map[string]any{"role": "assistant", "content": "Fixed"})},
			}
		case q.Session == "s1" && q.Type == "TOOL":
			return []langfuse.Observation{
				{Trace: "t1", Name: "Tool: Edit", Start: at(2), Input: raw(map[string]any{"file_path": "src/invoice.ts", "old_string": "a"})},
				{Trace: "t1", Name: "Tool: Read", Start: at(1), Input: raw(map[string]any{"file_path": "src/invoice.ts"})},
				{Trace: "t2", Name: "Tool: Bash", Start: at(11), Level: "ERROR", Input: raw(map[string]any{"command": "pnpm test", "description": "Run tests"})},
				{Trace: "t2", Name: "Tool: mcp__clickup__get_task", Start: at(12), Input: raw(map[string]any{"task_id": 42})},
			}
		case q.Trace == Trace("s1", 1) && q.Root:
			return []langfuse.Observation{{ID: "r1", Trace: q.Trace, User: "user@example.com", Start: at(0)}}
		case q.Trace == Trace("s1", 1) && q.Type == "GENERATION":
			return []langfuse.Observation{
				{Parent: "r1", Start: at(3), Output: raw(map[string]any{"role": "assistant", "thinking": []any{map[string]any{"type": "thinking", "content": "Check the totals"}}})},
				{Parent: "agent", Start: at(2), Output: raw(map[string]any{"role": "assistant", "thinking": []any{map[string]any{"type": "thinking", "content": "Subagent thought"}}})},
				{Parent: "r1", Start: at(1), Output: raw(map[string]any{"role": "assistant", "thinking": []any{map[string]any{"type": "thinking", "content": "Read the file first"}}})},
			}
		}
		return nil
	}
	data := &source{rows: rows}
	audits := &recorder{}
	people := directory{
		people: map[string]namespaces.Person{
			"user@example.com":  {Email: "user@example.com", Name: "Lin Xiao", Namespace: "rd/platform", Active: true},
			"admin@example.com": {Email: "admin@example.com", Name: "Chen Mo", Namespace: "it", Active: true},
		},
		admins: map[string]string{"admin@example.com": "rd/platform"},
	}
	service := New(data, people, audits, slog.New(slog.DiscardHandler))
	service.now = func() time.Time { return now }
	return service, data, audits
}

func call(handler http.HandlerFunc, viewer, target string, values map[string]string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, target, nil)
	for name, value := range values {
		request.SetPathValue(name, value)
	}
	request = request.WithContext(auth.With(request.Context(), viewer))
	response := httptest.NewRecorder()
	handler(response, request)
	return response
}

func decodeBody[T any](t *testing.T, response *httptest.ResponseRecorder) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(response.Body.Bytes(), &value); err != nil {
		t.Fatalf("body %s: %v", response.Body, err)
	}
	return value
}

func TestListGroupsTurnsIntoSessions(t *testing.T) {
	service, data, _ := fixture()

	response := call(service.List, "admin@example.com", "/api/admin/conversations?email=User@Example.com&period=week", nil)

	if response.Code != http.StatusOK {
		t.Fatalf("response = %d %s", response.Code, response.Body)
	}
	list := decodeBody[[]Conversation](t, response)
	if len(list) != 2 || list[0].Session != "s2" || list[1].Session != "s1" {
		t.Fatalf("list = %+v", list)
	}
	first := list[1]
	if first.Turns != 2 || first.Tokens != 130 || *first.Project != "tandem" || !first.Started.Equal(at(0)) || !first.Ended.Equal(at(10)) {
		t.Fatalf("session = %+v", first)
	}
	if list[0].Project != nil || list[0].Tokens != 7 {
		t.Fatalf("session = %+v", list[0])
	}
	if query := data.queries[0]; !query.From.Equal(now.Add(-7*24*time.Hour)) || !query.To.Equal(now) || query.User != "user@example.com" {
		t.Fatalf("query = %+v", query)
	}
}

func TestListChecksInput(t *testing.T) {
	service, _, _ := fixture()
	cases := map[string]int{
		"/api/admin/conversations?email=user@example.com&period=year":     http.StatusBadRequest,
		"/api/admin/conversations?period=week":                            http.StatusBadRequest,
		"/api/admin/conversations?email=nobody@example.com&period=week":   http.StatusNotFound,
		"/api/admin/conversations?email=admin@example.com&period=quarter": http.StatusForbidden,
	}
	for target, status := range cases {
		if response := call(service.List, "admin@example.com", target, nil); response.Code != status {
			t.Errorf("%s = %d %s", target, response.Code, response.Body)
		}
	}
}

func TestShowBuildsTheTranscriptAndAudits(t *testing.T) {
	service, _, audits := fixture()

	response := call(service.Show, "admin@example.com", "/api/admin/conversations/s1", map[string]string{"session": "s1"})

	if response.Code != http.StatusOK {
		t.Fatalf("response = %d %s", response.Code, response.Body)
	}
	transcript := decodeBody[Transcript](t, response)
	if transcript.Email != "user@example.com" || transcript.Name != "Lin Xiao" || *transcript.Project != "tandem" || len(transcript.Turns) != 2 {
		t.Fatalf("transcript = %+v", transcript)
	}
	first, second := transcript.Turns[0], transcript.Turns[1]
	if first.Number != 1 || first.Prompt != "Fix the invoice" || first.Answer != "Fixed" || first.State != "done" || !first.Ended.Equal(at(5)) {
		t.Fatalf("first turn = %+v", first)
	}
	if len(first.Calls) != 2 || first.Calls[0] != (Call{Tool: "Read", Input: "src/invoice.ts", OK: true}) || first.Calls[1].Tool != "Edit" {
		t.Fatalf("first calls = %+v", first.Calls)
	}
	if second.Number != 2 || second.State != "interrupted" || second.Calls[0] != (Call{Tool: "Bash", Input: "pnpm test", OK: false}) || second.Calls[1].Input != `{"task_id":42}` {
		t.Fatalf("second turn = %+v", second)
	}
	if len(audits.records) != 1 || audits.records[0]["actor"] != "admin@example.com" || audits.records[0]["action"] != "view" || audits.records[0]["target"] != "user@example.com" {
		t.Fatalf("audits = %+v", audits.records)
	}
}

func TestShowRefusesOutsideTheScope(t *testing.T) {
	service, data, audits := fixture()

	response := call(service.Show, "user@example.com", "/api/admin/conversations/s1", map[string]string{"session": "s1"})

	if response.Code != http.StatusForbidden || len(audits.records) != 0 || len(data.queries) != 1 {
		t.Fatalf("response = %d, audits = %v, queries = %d", response.Code, audits.records, len(data.queries))
	}
}

func TestShowFailsClosedWhenTheAuditFails(t *testing.T) {
	service, _, audits := fixture()
	audits.err = errors.New("database down")

	response := call(service.Show, "admin@example.com", "/api/admin/conversations/s1", map[string]string{"session": "s1"})

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("response = %d %s", response.Code, response.Body)
	}
}

func TestShowUnknownSession(t *testing.T) {
	service, _, _ := fixture()

	response := call(service.Show, "admin@example.com", "/api/admin/conversations/missing", map[string]string{"session": "missing"})

	if response.Code != http.StatusNotFound {
		t.Fatalf("response = %d", response.Code)
	}
}

func TestThinkingReturnsTheMainAgentInOrder(t *testing.T) {
	service, data, audits := fixture()

	response := call(service.Thinking, "admin@example.com", "/api/admin/conversations/s1/turns/1/thinking", map[string]string{"session": "s1", "turn": "1"})

	if response.Code != http.StatusOK {
		t.Fatalf("response = %d %s", response.Code, response.Body)
	}
	thinking := decodeBody[[]string](t, response)
	if len(thinking) != 2 || thinking[0] != "Read the file first" || thinking[1] != "Check the totals" {
		t.Fatalf("thinking = %v", thinking)
	}
	if data.queries[0].Trace != "ea4cb38773dbeb62118b1a71f70929c7" {
		t.Fatalf("trace = %s", data.queries[0].Trace)
	}
	if len(audits.records) != 1 || audits.records[0]["detail"].(map[string]any)["turn"] != 1 {
		t.Fatalf("audits = %+v", audits.records)
	}
}

func TestTraceMatchesTheLangfuseSeed(t *testing.T) {
	if got := Trace("session-simple", 1); got != "8086b27159610511694fa5cc3a2c249f" {
		t.Fatalf("trace = %s", got)
	}
}

func TestThinkingRejectsBadTurns(t *testing.T) {
	service, _, _ := fixture()

	response := call(service.Thinking, "admin@example.com", "/api/admin/conversations/s1/turns/0/thinking", map[string]string{"session": "s1", "turn": "0"})

	if response.Code != http.StatusBadRequest {
		t.Fatalf("response = %d", response.Code)
	}
}
