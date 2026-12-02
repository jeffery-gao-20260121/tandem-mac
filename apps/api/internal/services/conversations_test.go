package services

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

var now = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

type source struct {
	rows    func(domain.Query) []domain.Observation
	queries []domain.Query
}

func (s *source) Observations(_ context.Context, q domain.Query) ([]domain.Observation, error) {
	s.queries = append(s.queries, q)
	return s.rows(q), nil
}

func (s *source) Health(context.Context) (string, error) {
	return "4.80.1", nil
}

type store struct {
	schemas.Querier
	people  map[string]schemas.PersonRow
	admins  map[string]string
	records []schemas.RecordParams
	err     error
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

func (s *store) Record(_ context.Context, p schemas.RecordParams) error {
	if s.err != nil {
		return s.err
	}
	s.records = append(s.records, p)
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

func fixture() (*Services, *source, *store) {
	end := at(5)
	rows := func(q domain.Query) []domain.Observation {
		switch {
		case q.User != "" && q.Root:
			return []domain.Observation{
				{ID: "r2", Trace: "t2", Session: "s1", Start: at(10), Metadata: map[string]any{"project": "tandem"}},
				{ID: "r1", Trace: "t1", Session: "s1", Start: at(0), End: &end, Metadata: map[string]any{"project": "tandem"}},
				{ID: "r3", Trace: "t3", Session: "s2", Start: at(60)},
			}
		case q.User != "" && q.Type == "GENERATION":
			return []domain.Observation{
				{Session: "s1", Usage: map[string]int64{"input": 100, "output": 20, "total": 120}},
				{Session: "s1", Usage: map[string]int64{"input": 5, "output": 5}},
				{Session: "s2", Usage: map[string]int64{"total": 7}},
			}
		case q.Session == "s1" && q.Root:
			return []domain.Observation{
				{ID: "r2", Trace: "t2", User: "user@example.com", Start: at(10), Level: "WARNING", Metadata: map[string]any{"turn_number": "2", "project": "tandem"}, Input: raw(map[string]any{"role": "user", "content": "Run the tests"}), Output: raw(map[string]any{"role": "assistant", "content": "Stopped"})},
				{ID: "r1", Trace: "t1", User: "user@example.com", Start: at(0), End: &end, Metadata: map[string]any{"turn_number": float64(1), "project": "tandem"}, Input: raw(map[string]any{"role": "user", "content": []any{"Fix the invoice", map[string]any{"type": "image"}}}), Output: raw(map[string]any{"role": "assistant", "content": "Fixed"})},
			}
		case q.Session == "s1" && q.Type == "TOOL":
			return []domain.Observation{
				{Trace: "t1", Name: "Tool: Edit", Start: at(2), Input: raw(map[string]any{"file_path": "src/invoice.ts", "old_string": "a"})},
				{Trace: "t1", Name: "Tool: Read", Start: at(1), Input: raw(map[string]any{"file_path": "src/invoice.ts"})},
				{Trace: "t2", Name: "Tool: Bash", Start: at(11), Level: "ERROR", Input: raw(map[string]any{"command": "pnpm test", "description": "Run tests"})},
				{Trace: "t2", Name: "Tool: mcp__clickup__get_task", Start: at(12), Input: raw(map[string]any{"task_id": 42})},
			}
		case q.Trace == domain.Trace("s1", 1) && q.Root:
			return []domain.Observation{{ID: "r1", Trace: q.Trace, User: "user@example.com", Start: at(0)}}
		case q.Trace == domain.Trace("s1", 1) && q.Type == "GENERATION":
			return []domain.Observation{
				{Parent: "r1", Start: at(3), Output: raw(map[string]any{"role": "assistant", "thinking": []any{map[string]any{"type": "thinking", "content": "Check the totals"}}})},
				{Parent: "agent", Start: at(2), Output: raw(map[string]any{"role": "assistant", "thinking": []any{map[string]any{"type": "thinking", "content": "Subagent thought"}}})},
				{Parent: "r1", Start: at(1), Output: raw(map[string]any{"role": "assistant", "thinking": []any{map[string]any{"type": "thinking", "content": "Read the file first"}}})},
			}
		}
		return nil
	}
	data := &source{rows: rows}
	people := &store{
		people: map[string]schemas.PersonRow{
			"user@example.com":  {Email: "user@example.com", Name: "Lin Xiao", Namespace: "rd/platform", Active: true},
			"admin@example.com": {Email: "admin@example.com", Name: "Chen Mo", Namespace: "it", Active: true},
		},
		admins: map[string]string{"admin@example.com": "rd/platform"},
	}
	s := New(Options{Store: people, Source: data})
	s.now = func() time.Time { return now }
	return s, data, people
}

func TestConversationsGroupTurnsIntoSessions(t *testing.T) {
	s, data, _ := fixture()

	list, err := s.Conversations(context.Background(), "admin@example.com", models.ConversationsInput{Email: "User@Example.com", Period: "week"})

	if err != nil || len(list) != 2 || list[0].Session != "s2" || list[1].Session != "s1" {
		t.Fatalf("list = %+v, %v", list, err)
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

func TestConversationsCheckThePerson(t *testing.T) {
	s, _, _ := fixture()
	cases := map[string]error{
		"nobody@example.com": domain.ErrMissing,
		"admin@example.com":  domain.ErrForbidden,
	}
	for email, want := range cases {
		if _, err := s.Conversations(context.Background(), "admin@example.com", models.ConversationsInput{Email: email, Period: "quarter"}); !errors.Is(err, want) {
			t.Errorf("%s: error = %v", email, err)
		}
	}
}

func TestTranscriptBuildsTheTurnsAndAudits(t *testing.T) {
	s, _, people := fixture()

	transcript, err := s.Transcript(context.Background(), "admin@example.com", models.SessionPath{Session: "s1"})

	if err != nil || transcript.Email != "user@example.com" || transcript.Name != "Lin Xiao" || *transcript.Project != "tandem" || len(transcript.Turns) != 2 {
		t.Fatalf("transcript = %+v, %v", transcript, err)
	}
	first, second := transcript.Turns[0], transcript.Turns[1]
	if first.Number != 1 || first.Prompt != "Fix the invoice" || first.Answer != "Fixed" || first.State != "done" || !first.Ended.Equal(at(5)) {
		t.Fatalf("first turn = %+v", first)
	}
	if len(first.Calls) != 2 || first.Calls[0] != (models.Call{Tool: "Read", Input: "src/invoice.ts", OK: true}) || first.Calls[1].Tool != "Edit" {
		t.Fatalf("first calls = %+v", first.Calls)
	}
	if second.Number != 2 || second.State != "interrupted" || second.Calls[0] != (models.Call{Tool: "Bash", Input: "pnpm test", OK: false}) || second.Calls[1].Input != `{"task_id":42}` {
		t.Fatalf("second turn = %+v", second)
	}
	if len(people.records) != 1 || people.records[0].Actor != "admin@example.com" || people.records[0].Action != "view" || *people.records[0].Target != "user@example.com" {
		t.Fatalf("audits = %+v", people.records)
	}
}

func TestTranscriptRefusesOutsideTheScope(t *testing.T) {
	s, data, people := fixture()

	_, err := s.Transcript(context.Background(), "user@example.com", models.SessionPath{Session: "s1"})

	if !errors.Is(err, domain.ErrForbidden) || len(people.records) != 0 || len(data.queries) != 1 {
		t.Fatalf("error = %v, audits = %v, queries = %d", err, people.records, len(data.queries))
	}
}

func TestTranscriptFailsClosedWhenTheAuditFails(t *testing.T) {
	s, _, people := fixture()
	people.err = errors.New("database down")

	if _, err := s.Transcript(context.Background(), "admin@example.com", models.SessionPath{Session: "s1"}); err == nil {
		t.Fatal("expected an error")
	}
}

func TestTranscriptOfAnUnknownSession(t *testing.T) {
	s, _, _ := fixture()

	if _, err := s.Transcript(context.Background(), "admin@example.com", models.SessionPath{Session: "missing"}); !errors.Is(err, domain.ErrMissing) {
		t.Fatalf("error = %v", err)
	}
}

func TestThinkingReturnsTheMainAgentInOrder(t *testing.T) {
	s, data, people := fixture()

	thinking, err := s.Thinking(context.Background(), "admin@example.com", models.TurnPath{Session: "s1", Turn: 1})

	if err != nil || len(thinking) != 2 || thinking[0] != "Read the file first" || thinking[1] != "Check the totals" {
		t.Fatalf("thinking = %v, %v", thinking, err)
	}
	if data.queries[0].Trace != "ea4cb38773dbeb62118b1a71f70929c7" {
		t.Fatalf("trace = %s", data.queries[0].Trace)
	}
	var detail map[string]any
	if len(people.records) != 1 || json.Unmarshal(people.records[0].Detail, &detail) != nil || detail["turn"] != float64(1) {
		t.Fatalf("audits = %+v", people.records)
	}
}
