package services

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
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

func (s *Services) Conversations(ctx context.Context, viewer string, in models.ConversationsInput) ([]models.Conversation, error) {
	person, err := s.allow(ctx, viewer, in.Email)
	if err != nil {
		return nil, err
	}
	to := s.now()
	from := to.Add(-periods[in.Period])
	roots, err := s.source.Observations(ctx, domain.Query{From: from, To: to, User: person.Email, Root: true, Fields: []string{"core", "basic", "metadata"}, Expand: []string{"project"}})
	if err != nil {
		return nil, err
	}
	generations, err := s.source.Observations(ctx, domain.Query{From: from, To: to, User: person.Email, Type: "GENERATION", Fields: []string{"core", "basic", "usage"}})
	if err != nil {
		return nil, err
	}
	return summarize(roots, generations), nil
}

func (s *Services) Transcript(ctx context.Context, viewer string, in models.SessionPath) (models.Transcript, error) {
	to := s.now()
	from := to.Add(-retention)
	roots, err := s.source.Observations(ctx, domain.Query{From: from, To: to, Session: in.Session, Root: true, Fields: []string{"core", "basic", "io", "metadata"}, Expand: []string{"project", "turn_number"}})
	if err != nil {
		return models.Transcript{}, err
	}
	if len(roots) == 0 || roots[0].User == "" {
		return models.Transcript{}, domain.ErrMissing
	}
	person, err := s.allow(ctx, viewer, roots[0].User)
	if err != nil {
		return models.Transcript{}, err
	}
	tools, err := s.source.Observations(ctx, domain.Query{From: from, To: to, Session: in.Session, Type: "TOOL", Fields: []string{"core", "basic", "io"}})
	if err != nil {
		return models.Transcript{}, err
	}
	if err := s.view(ctx, viewer, person.Email, map[string]any{"session": in.Session}); err != nil {
		return models.Transcript{}, err
	}
	return models.Transcript{Email: person.Email, Name: person.Name, Session: in.Session, Project: project(roots), Turns: transcript(roots, tools)}, nil
}

func (s *Services) Thinking(ctx context.Context, viewer string, in models.TurnPath) ([]string, error) {
	trace := domain.Trace(in.Session, in.Turn)
	to := s.now()
	from := to.Add(-retention)
	roots, err := s.source.Observations(ctx, domain.Query{From: from, To: to, Trace: trace, Root: true, Fields: []string{"core", "basic"}})
	if err != nil {
		return nil, err
	}
	if len(roots) == 0 || roots[0].User == "" {
		return nil, domain.ErrMissing
	}
	person, err := s.allow(ctx, viewer, roots[0].User)
	if err != nil {
		return nil, err
	}
	generations, err := s.source.Observations(ctx, domain.Query{From: from, To: to, Trace: trace, Type: "GENERATION", Fields: []string{"core", "basic", "io"}})
	if err != nil {
		return nil, err
	}
	if err := s.view(ctx, viewer, person.Email, map[string]any{"session": in.Session, "turn": in.Turn}); err != nil {
		return nil, err
	}
	return reasoning(roots[0].ID, generations), nil
}

func summarize(roots, generations []domain.Observation) []models.Conversation {
	index := map[string]*models.Conversation{}
	for _, root := range roots {
		if root.Session == "" {
			continue
		}
		conversation, ok := index[root.Session]
		if !ok {
			conversation = &models.Conversation{Session: root.Session, Started: root.Start, Ended: finish(root)}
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
	list := make([]models.Conversation, 0, len(index))
	for _, conversation := range index {
		list = append(list, *conversation)
	}
	slices.SortFunc(list, func(a, b models.Conversation) int { return b.Started.Compare(a.Started) })
	return list
}

func transcript(roots, tools []domain.Observation) []models.Turn {
	calls := map[string][]domain.Observation{}
	for _, tool := range tools {
		calls[tool.Trace] = append(calls[tool.Trace], tool)
	}
	turns := make([]models.Turn, 0, len(roots))
	for _, root := range roots {
		group := calls[root.Trace]
		slices.SortFunc(group, chronological)
		turn := models.Turn{
			Number:  number(root.Metadata["turn_number"]),
			Started: root.Start,
			Ended:   finish(root),
			State:   state(root.Level),
			Prompt:  content(root.Input),
			Answer:  content(root.Output),
			Calls:   make([]models.Call, 0, len(group)),
		}
		for _, tool := range group {
			turn.Calls = append(turn.Calls, models.Call{Tool: strings.TrimPrefix(tool.Name, "Tool: "), Input: summary(tool.Input), OK: tool.Level != "ERROR"})
		}
		turns = append(turns, turn)
	}
	slices.SortFunc(turns, func(a, b models.Turn) int {
		return cmp.Or(cmp.Compare(a.Number, b.Number), a.Started.Compare(b.Started))
	})
	return turns
}

func reasoning(root string, generations []domain.Observation) []string {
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

func project(roots []domain.Observation) *string {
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

func finish(observation domain.Observation) time.Time {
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

func chronological(a, b domain.Observation) int {
	return a.Start.Compare(b.Start)
}
