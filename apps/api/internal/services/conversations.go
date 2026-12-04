package services

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

const (
	retention = 90 * 24 * time.Hour
	clipped   = 300
)

var (
	salient = []string{"file_path", "command", "pattern", "query", "url", "skill", "path", "notebook_path", "description", "prompt"}
)

type sight struct {
	member schemas.MemberRow
	whole  bool
	turns  map[string]bool
}

func (v sight) sees(session string, turn int) bool {
	return v.whole || v.turns[domain.TurnID(session, turn)]
}

func (s *Services) look(ctx context.Context, viewer domain.Viewer, email, session string, since time.Time) (sight, error) {
	coverage, err := s.scope(ctx, viewer, domain.ConversationsRead)
	if err != nil {
		return sight{}, err
	}
	member, err := s.member(ctx, viewer.Organization, strings.ToLower(email))
	if err != nil {
		return sight{}, err
	}
	view := sight{member: member, whole: coverage.Covers(memberTarget(member)), turns: map[string]bool{}}
	if view.whole {
		return view, nil
	}
	rows, err := s.store.Attributions(ctx, schemas.AttributionsParams{Organization: viewer.Organization, Email: member.Member.Email, Session: optional(session), Since: since})
	if err != nil {
		return view, fmt.Errorf("find the projects of the turns of %s: %w", member.Member.Email, err)
	}
	for _, row := range rows {
		if row.Project != nil && coverage.Covers(domain.ProjectTarget(*row.Project, row.Path)) {
			view.turns[domain.TurnID(row.Session, int(row.Number))] = true
		}
	}
	return view, nil
}

func (s *Services) ConversationMembers(ctx context.Context, viewer domain.Viewer, in models.ReviewablesInput) (models.Page[models.Person], error) {
	return personCatalog.browse(ctx, s, browsing{viewer: viewer, input: in, action: "tandem.conversations.export"}, func() ([]models.Person, error) {
		coverage, err := s.scope(ctx, viewer, domain.ConversationsRead)
		if err != nil {
			return nil, err
		}
		rows, err := s.store.Viewable(ctx, schemas.ViewableParams{Organization: viewer.Organization, Whole: coverage.Whole, Paths: coverage.Paths(), Emails: coverage.Emails(), Projects: coverage.Identifiers()})
		if err != nil {
			return nil, fmt.Errorf("list the members whose conversations you can read: %w", err)
		}
		tree, err := s.tree(ctx, viewer.Organization)
		if err != nil {
			return nil, err
		}
		list := make([]models.Person, 0, len(rows))
		for _, row := range rows {
			list = append(list, models.Person{Email: row.Email, Name: row.Name, Unit: slugs(tree, row.Unit)})
		}
		return list, nil
	})
}

func (s *Services) Conversations(ctx context.Context, viewer domain.Viewer, in models.ConversationsInput) (models.Page[models.Conversation], error) {
	return conversationCatalog.browse(ctx, s, browsing{viewer: viewer, input: in, action: "tandem.conversations.export"}, func() ([]models.Conversation, error) {
		to := s.now()
		from := to.Add(-time.Duration(in.Days) * 24 * time.Hour)
		view, err := s.look(ctx, viewer, in.Email, "", from)
		if err != nil {
			return nil, err
		}
		email := view.member.Member.Email
		roots, err := s.archive.Observations(ctx, domain.Query{From: from, To: to, User: email, Root: true, Fields: []string{"core", "basic", "metadata"}, Expand: []string{"project", "turn_number"}})
		if err != nil {
			return nil, err
		}
		roots = slices.DeleteFunc(roots, func(root domain.Observation) bool {
			return !view.sees(root.Session, number(root.Metadata["turn_number"]))
		})
		if !view.whole && len(view.turns) == 0 {
			return nil, domain.Denial{Permission: domain.ConversationsRead}
		}
		generations, err := s.archive.Observations(ctx, domain.Query{From: from, To: to, User: email, Type: "GENERATION", Fields: []string{"core", "basic", "usage"}})
		if err != nil {
			return nil, err
		}
		return summarize(roots, generations), nil
	})
}

func (s *Services) Transcript(ctx context.Context, viewer domain.Viewer, in models.SessionPath) (models.Transcript, error) {
	to := s.now()
	from := to.Add(-retention)
	roots, err := s.archive.Observations(ctx, domain.Query{From: from, To: to, Session: in.Session, Root: true, Fields: []string{"core", "basic", "io", "metadata"}, Expand: []string{"project", "turn_number"}})
	if err != nil {
		return models.Transcript{}, err
	}
	if len(roots) == 0 || roots[0].User == "" {
		return models.Transcript{}, domain.Missing("Conversation not found")
	}
	view, err := s.look(ctx, viewer, roots[0].User, in.Session, from)
	if err != nil {
		return models.Transcript{}, err
	}
	roots = slices.DeleteFunc(roots, func(root domain.Observation) bool {
		return !view.sees(root.Session, number(root.Metadata["turn_number"]))
	})
	if len(roots) == 0 {
		return models.Transcript{}, domain.Denial{Permission: domain.ConversationsRead}
	}
	start, end := extent(roots, to)
	tools, err := s.archive.Observations(ctx, domain.Query{From: start, To: end, Session: in.Session, Type: "TOOL", Fields: []string{"core", "basic", "io"}})
	if err != nil {
		return models.Transcript{}, err
	}
	turns := make([]int, 0, len(roots))
	for _, root := range roots {
		turns = append(turns, number(root.Metadata["turn_number"]))
	}
	email := view.member.Member.Email
	if err := s.view(ctx, viewer, email, map[string]any{"session": in.Session, "turns": turns}); err != nil {
		return models.Transcript{}, err
	}
	return models.Transcript{Email: email, Name: view.member.Member.Name, Session: in.Session, Folder: folder(roots), Turns: transcript(roots, tools)}, nil
}

func (s *Services) Thinking(ctx context.Context, viewer domain.Viewer, in models.TurnPath) ([]string, error) {
	trace := domain.Trace(in.Session, in.Turn)
	to := s.now()
	from := to.Add(-retention)
	roots, err := s.archive.Observations(ctx, domain.Query{From: from, To: to, Trace: trace, Root: true, Fields: []string{"core", "basic"}})
	if err != nil {
		return nil, err
	}
	if len(roots) == 0 || roots[0].User == "" {
		return nil, domain.Missing("Turn not found")
	}
	view, err := s.look(ctx, viewer, roots[0].User, in.Session, from)
	if err != nil {
		return nil, err
	}
	if !view.sees(in.Session, in.Turn) {
		return nil, domain.Denial{Permission: domain.ConversationsRead}
	}
	start, end := extent(roots[:1], to)
	generations, err := s.archive.Observations(ctx, domain.Query{From: start, To: end, Trace: trace, Type: "GENERATION", Fields: []string{"core", "basic", "io"}})
	if err != nil {
		return nil, err
	}
	if err := s.view(ctx, viewer, view.member.Member.Email, map[string]any{"session": in.Session, "turn": in.Turn}); err != nil {
		return nil, err
	}
	return reasoning(roots[0].ID, generations), nil
}

func summarize(roots, generations []domain.Observation) []models.Conversation {
	index := map[string]*models.Conversation{}
	traces := map[string]bool{}
	for _, root := range roots {
		if root.Session == "" {
			continue
		}
		traces[root.Trace] = true
		conversation, ok := index[root.Session]
		if !ok {
			conversation = &models.Conversation{Session: root.Session, Started: root.Start, Ended: finish(root)}
			index[root.Session] = conversation
		}
		conversation.Turns++
		conversation.Started = earliest(conversation.Started, root.Start)
		conversation.Ended = latest(conversation.Ended, finish(root))
		if conversation.Folder == nil {
			conversation.Folder = text(root.Metadata["project"])
		}
	}
	for _, generation := range generations {
		if conversation, ok := index[generation.Session]; ok && traces[generation.Trace] {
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
		output, _ := parse(generation.Output).(map[string]any)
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

func folder(roots []domain.Observation) *string {
	for _, root := range roots {
		if value := text(root.Metadata["project"]); value != nil {
			return value
		}
	}
	return nil
}

func parse(raw json.RawMessage) any {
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
	switch value := parse(raw).(type) {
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
	value := parse(raw)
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

func (s *Services) view(ctx context.Context, viewer domain.Viewer, email string, details map[string]any) error {
	return record(ctx, s.store, audit{organization: viewer.Organization, actor: viewer, action: domain.ConversationsRead, kind: "member", target: email, details: details})
}

func extent(roots []domain.Observation, now time.Time) (time.Time, time.Time) {
	start, end := now, roots[0].Start
	for _, root := range roots {
		finish := now
		if root.End != nil {
			finish = *root.End
		}
		if root.Start.Before(start) {
			start = root.Start
		}
		if finish.After(end) {
			end = finish
		}
	}
	return start.Add(-time.Minute), end.Add(time.Minute)
}

var personCatalog = catalog[models.Person]{
	key: func(p models.Person) string { return p.Email },
	sorts: map[string]func(models.Person) any{
		"name":  func(p models.Person) any { return p.Name },
		"email": func(p models.Person) any { return p.Email },
	},
	filters: map[string]func(models.Person) []string{
		"unit": func(p models.Person) []string { return ancestry(p.Unit) },
	},
	search: []func(models.Person) string{
		func(p models.Person) string { return p.Name },
		func(p models.Person) string { return p.Email },
	},
}

var conversationCatalog = catalog[models.Conversation]{
	key: func(c models.Conversation) string { return c.Session },
	sorts: map[string]func(models.Conversation) any{
		"started": func(c models.Conversation) any { return c.Started },
		"turns":   func(c models.Conversation) any { return c.Turns },
		"tokens":  func(c models.Conversation) any { return c.Tokens },
	},
	filters: map[string]func(models.Conversation) []string{
		"folder": func(c models.Conversation) []string { return present(c.Folder) },
	},
	search: []func(models.Conversation) string{
		func(c models.Conversation) string { return plain(c.Folder) },
		func(c models.Conversation) string { return c.Session },
	},
}
