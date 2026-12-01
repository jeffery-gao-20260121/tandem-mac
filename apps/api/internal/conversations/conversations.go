package conversations

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mspbots/tandem/apps/api/internal/auth"
	"github.com/mspbots/tandem/apps/api/internal/langfuse"
	"github.com/mspbots/tandem/apps/api/internal/namespaces"
	"github.com/mspbots/tandem/apps/api/internal/server"
)

const (
	retention = 90 * 24 * time.Hour
	clipped   = 300
)

var (
	periods = map[string]time.Duration{
		"day":     24 * time.Hour,
		"week":    7 * 24 * time.Hour,
		"month":   30 * 24 * time.Hour,
		"quarter": retention,
	}
	salient = []string{"file_path", "command", "pattern", "query", "url", "skill", "path", "notebook_path", "description", "prompt"}
)

type Source interface {
	Observations(ctx context.Context, q langfuse.Query) ([]langfuse.Observation, error)
}

type Directory interface {
	Person(ctx context.Context, email string) (namespaces.Person, error)
	Allowed(ctx context.Context, viewer, role, namespace string) (bool, error)
}

type Recorder interface {
	Record(ctx context.Context, actor, action, target string, detail map[string]any) error
}

type Service struct {
	source Source
	people Directory
	audit  Recorder
	log    *slog.Logger
	now    func() time.Time
}

type Conversation struct {
	Session string    `json:"session"`
	Project *string   `json:"project"`
	Started time.Time `json:"started"`
	Ended   time.Time `json:"ended"`
	Turns   int       `json:"turns"`
	Tokens  int64     `json:"tokens"`
}

type Call struct {
	Tool  string `json:"tool"`
	Input string `json:"input"`
	OK    bool   `json:"ok"`
}

type Turn struct {
	Number  int       `json:"turn"`
	Started time.Time `json:"started"`
	Ended   time.Time `json:"ended"`
	State   string    `json:"state"`
	Prompt  string    `json:"prompt"`
	Answer  string    `json:"answer"`
	Calls   []Call    `json:"calls"`
}

type Transcript struct {
	Email   string  `json:"email"`
	Name    string  `json:"name"`
	Session string  `json:"session"`
	Project *string `json:"project"`
	Turns   []Turn  `json:"turns"`
}

func New(source Source, people Directory, audit Recorder, log *slog.Logger) *Service {
	return &Service{source: source, people: people, audit: audit, log: log, now: time.Now}
}

func (s *Service) List(w http.ResponseWriter, r *http.Request) {
	email := strings.ToLower(r.URL.Query().Get("email"))
	span, ok := periods[r.URL.Query().Get("period")]
	if email == "" || !ok {
		server.Fail(w, http.StatusBadRequest, "invalid_request", "email and period are required")
		return
	}
	person, ok := s.allow(w, r, email)
	if !ok {
		return
	}
	to := s.now()
	from := to.Add(-span)
	roots, err := s.source.Observations(r.Context(), langfuse.Query{From: from, To: to, User: person.Email, Root: true, Fields: []string{"core", "basic", "metadata"}, Expand: []string{"project"}})
	if err != nil {
		s.unavailable(w, r, err)
		return
	}
	generations, err := s.source.Observations(r.Context(), langfuse.Query{From: from, To: to, User: person.Email, Type: "GENERATION", Fields: []string{"core", "basic", "usage"}})
	if err != nil {
		s.unavailable(w, r, err)
		return
	}
	server.JSON(w, http.StatusOK, summarize(roots, generations))
}

func (s *Service) Show(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("session")
	to := s.now()
	from := to.Add(-retention)
	roots, err := s.source.Observations(r.Context(), langfuse.Query{From: from, To: to, Session: id, Root: true, Fields: []string{"core", "basic", "io", "metadata"}, Expand: []string{"project", "turn_number"}})
	if err != nil {
		s.unavailable(w, r, err)
		return
	}
	if len(roots) == 0 || roots[0].User == "" {
		server.Missing(w, r)
		return
	}
	person, ok := s.allow(w, r, roots[0].User)
	if !ok {
		return
	}
	tools, err := s.source.Observations(r.Context(), langfuse.Query{From: from, To: to, Session: id, Type: "TOOL", Fields: []string{"core", "basic", "io"}})
	if err != nil {
		s.unavailable(w, r, err)
		return
	}
	if !s.record(w, r, person.Email, map[string]any{"session": id}) {
		return
	}
	server.JSON(w, http.StatusOK, Transcript{
		Email:   person.Email,
		Name:    person.Name,
		Session: id,
		Project: project(roots),
		Turns:   transcript(roots, tools),
	})
}

func (s *Service) Thinking(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("session")
	number, err := strconv.Atoi(r.PathValue("turn"))
	if err != nil || number < 1 {
		server.Fail(w, http.StatusBadRequest, "invalid_request", "turn must be a positive number")
		return
	}
	trace := Trace(id, number)
	to := s.now()
	from := to.Add(-retention)
	roots, err := s.source.Observations(r.Context(), langfuse.Query{From: from, To: to, Trace: trace, Root: true, Fields: []string{"core", "basic"}})
	if err != nil {
		s.unavailable(w, r, err)
		return
	}
	if len(roots) == 0 || roots[0].User == "" {
		server.Missing(w, r)
		return
	}
	person, ok := s.allow(w, r, roots[0].User)
	if !ok {
		return
	}
	generations, err := s.source.Observations(r.Context(), langfuse.Query{From: from, To: to, Trace: trace, Type: "GENERATION", Fields: []string{"core", "basic", "io"}})
	if err != nil {
		s.unavailable(w, r, err)
		return
	}
	if !s.record(w, r, person.Email, map[string]any{"session": id, "turn": number}) {
		return
	}
	server.JSON(w, http.StatusOK, reasoning(roots[0].ID, generations))
}

func Trace(session string, turn int) string {
	sum := sha256.Sum256([]byte(session + ":" + strconv.Itoa(turn)))
	return hex.EncodeToString(sum[:16])
}

func (s *Service) allow(w http.ResponseWriter, r *http.Request, email string) (namespaces.Person, bool) {
	person, err := s.people.Person(r.Context(), email)
	if errors.Is(err, namespaces.ErrMissing) {
		server.Missing(w, r)
		return person, false
	}
	if err != nil {
		s.unavailable(w, r, err)
		return person, false
	}
	allowed, err := s.people.Allowed(r.Context(), auth.Viewer(r.Context()), "admin", person.Namespace)
	if err != nil {
		s.unavailable(w, r, err)
		return person, false
	}
	if !allowed {
		server.Fail(w, http.StatusForbidden, "forbidden", "admin role required")
		return person, false
	}
	return person, true
}

func (s *Service) record(w http.ResponseWriter, r *http.Request, email string, detail map[string]any) bool {
	if err := s.audit.Record(r.Context(), auth.Viewer(r.Context()), "view", email, detail); err != nil {
		s.unavailable(w, r, err)
		return false
	}
	return true
}

func (s *Service) unavailable(w http.ResponseWriter, r *http.Request, err error) {
	s.log.WarnContext(r.Context(), "conversation read failed", "request", server.Request(r.Context()), "error", err)
	server.Fail(w, http.StatusServiceUnavailable, "unavailable", "temporarily unavailable")
}

func summarize(roots, generations []langfuse.Observation) []Conversation {
	index := map[string]*Conversation{}
	for _, root := range roots {
		if root.Session == "" {
			continue
		}
		conversation, ok := index[root.Session]
		if !ok {
			conversation = &Conversation{Session: root.Session, Started: root.Start, Ended: finish(root)}
			index[root.Session] = conversation
		}
		conversation.Turns++
		conversation.Started = earliest(conversation.Started, root.Start)
		conversation.Ended = latest(conversation.Ended, finish(root))
		if conversation.Project == nil {
			conversation.Project = text(root.Metadata["project"])
		}
	}
	for _, generation := range generations {
		if conversation, ok := index[generation.Session]; ok {
			conversation.Tokens += usage(generation.Usage)
		}
	}
	list := make([]Conversation, 0, len(index))
	for _, conversation := range index {
		list = append(list, *conversation)
	}
	slices.SortFunc(list, func(a, b Conversation) int { return b.Started.Compare(a.Started) })
	return list
}

func transcript(roots, tools []langfuse.Observation) []Turn {
	calls := map[string][]langfuse.Observation{}
	for _, tool := range tools {
		calls[tool.Trace] = append(calls[tool.Trace], tool)
	}
	turns := make([]Turn, 0, len(roots))
	for _, root := range roots {
		group := calls[root.Trace]
		slices.SortFunc(group, chronological)
		turn := Turn{
			Number:  number(root.Metadata["turn_number"]),
			Started: root.Start,
			Ended:   finish(root),
			State:   state(root.Level),
			Prompt:  content(root.Input),
			Answer:  content(root.Output),
			Calls:   make([]Call, 0, len(group)),
		}
		for _, tool := range group {
			turn.Calls = append(turn.Calls, Call{Tool: strings.TrimPrefix(tool.Name, "Tool: "), Input: summary(tool.Input), OK: tool.Level != "ERROR"})
		}
		turns = append(turns, turn)
	}
	slices.SortFunc(turns, func(a, b Turn) int { return cmp.Or(cmp.Compare(a.Number, b.Number), a.Started.Compare(b.Started)) })
	return turns
}

func reasoning(root string, generations []langfuse.Observation) []string {
	slices.SortFunc(generations, chronological)
	thinking := []string{}
	for _, generation := range generations {
		if generation.Parent != root {
			continue
		}
		output, _ := decode(generation.Output).(map[string]any)
		parts, _ := output["thinking"].([]any)
		for _, part := range parts {
			if block, ok := part.(map[string]any); ok {
				if value, ok := block["content"].(string); ok && value != "" {
					thinking = append(thinking, value)
				}
			}
		}
	}
	return thinking
}

func project(roots []langfuse.Observation) *string {
	for _, root := range roots {
		if value := text(root.Metadata["project"]); value != nil {
			return value
		}
	}
	return nil
}

func decode(raw json.RawMessage) any {
	var value any
	if len(raw) == 0 || json.Unmarshal(raw, &value) != nil {
		return nil
	}
	if encoded, ok := value.(string); ok {
		var inner any
		if json.Unmarshal([]byte(encoded), &inner) == nil {
			if _, structured := inner.(map[string]any); structured {
				return inner
			}
		}
		return encoded
	}
	return value
}

func content(raw json.RawMessage) string {
	switch value := decode(raw).(type) {
	case string:
		return value
	case map[string]any:
		return join(value["content"])
	}
	return ""
}

func join(value any) string {
	switch value := value.(type) {
	case string:
		return value
	case []any:
		parts := make([]string, 0, len(value))
		for _, item := range value {
			switch item := item.(type) {
			case string:
				parts = append(parts, item)
			case map[string]any:
				if piece, ok := item["text"].(string); ok {
					parts = append(parts, piece)
				}
			}
		}
		return strings.Join(parts, "\n")
	}
	return ""
}

func summary(raw json.RawMessage) string {
	value := decode(raw)
	if fields, ok := value.(map[string]any); ok {
		for _, key := range salient {
			if piece, ok := fields[key].(string); ok && piece != "" {
				return clip(piece)
			}
		}
	}
	switch value := value.(type) {
	case nil:
		return ""
	case string:
		return clip(value)
	default:
		encoded, _ := json.Marshal(value)
		return clip(string(encoded))
	}
}

func clip(value string) string {
	if utf8.RuneCountInString(value) <= clipped {
		return value
	}
	return string([]rune(value)[:clipped]) + "…"
}

func text(value any) *string {
	if piece, ok := value.(string); ok && piece != "" {
		return &piece
	}
	return nil
}

func number(value any) int {
	switch value := value.(type) {
	case float64:
		return int(value)
	case string:
		parsed, _ := strconv.Atoi(value)
		return parsed
	}
	return 0
}

func state(level string) string {
	switch level {
	case "ERROR":
		return "failed"
	case "WARNING":
		return "interrupted"
	}
	return "done"
}

func usage(details map[string]int64) int64 {
	if total, ok := details["total"]; ok {
		return total
	}
	var sum int64
	for _, value := range details {
		sum += value
	}
	return sum
}

func finish(observation langfuse.Observation) time.Time {
	if observation.End != nil {
		return *observation.End
	}
	return observation.Start
}

func earliest(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}

func latest(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

func chronological(a, b langfuse.Observation) int {
	return a.Start.Compare(b.Start)
}
