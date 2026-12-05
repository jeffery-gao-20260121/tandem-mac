package services

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

type audit struct {
	organization string
	actor        domain.Actor
	action       string
	kind         string
	target       string
	details      any
}

func record(ctx context.Context, q schemas.Querier, a audit) error {
	entry := schemas.RecordParams{Organization: optional(a.organization), Actor: a.actor.Label(), Action: a.action, TargetType: optional(a.kind), TargetID: optional(a.target)}
	details := a.details
	if viewer, ok := a.actor.(domain.Viewer); ok && viewer.Impersonating() {
		details = merged(details, "member", viewer.Member)
	}
	if key, ok := unwrap(a.actor).(domain.Key); ok {
		details = merged(details, "key", key.ID)
	}
	if details != nil {
		entry.Details = pack(details)
	}
	if err := q.Record(ctx, entry); err != nil {
		return fmt.Errorf("record the audit entry: %w", err)
	}
	return nil
}

func merged(details any, name, value string) map[string]any {
	result := map[string]any{}
	if details != nil {
		_ = json.Unmarshal(pack(details), &result)
	}
	if result == nil {
		result = map[string]any{}
	}
	result[name] = value
	return result
}

func (s *Services) Audits(ctx context.Context, viewer domain.Viewer, in models.AuditInput) (models.Page[models.Audit], error) {
	if err := s.can(ctx, viewer, domain.AuditsRead, domain.Target{}); err != nil {
		return models.Page[models.Audit]{}, err
	}
	return s.audits(ctx, viewer, false, []string{viewer.Organization}, in, "iam.audits.export")
}

func (s *Services) SystemAudits(ctx context.Context, viewer domain.Viewer, in models.SystemAuditInput) (models.Page[models.Audit], error) {
	if err := operate(viewer); err != nil {
		return models.Page[models.Audit]{}, err
	}
	return s.audits(ctx, viewer, true, in.Organization, in.AuditInput, "system.audits.export")
}

func (s *Services) audits(ctx context.Context, viewer domain.Viewer, system bool, organizations []string, in models.AuditInput, action string) (models.Page[models.Audit], error) {
	w, err := paging(in)
	if err != nil {
		return models.Page[models.Audit]{}, err
	}
	filter := schemas.CountAuditsParams{
		Administrator: domain.Administrator,
		System:        system,
		Organizations: some(organizations),
		Actors:        some(in.Actor),
		Actions:       some(in.Action),
		Types:         some(in.TargetType),
		Targets:       some(in.TargetID),
		Pattern:       like(in.Q),
		Since:         s.now().Add(-time.Duration(in.Days) * 24 * time.Hour),
	}
	rows, err := s.store.Audits(ctx, schemas.AuditsParams{
		Administrator: filter.Administrator, System: filter.System, Organizations: filter.Organizations, Actors: filter.Actors, Actions: filter.Actions,
		Types: filter.Types, Targets: filter.Targets, Pattern: filter.Pattern, Since: filter.Since, Sort: in.Sort, Skip: w.offset, Size: w.limit,
	})
	if err != nil {
		return models.Page[models.Audit]{}, fmt.Errorf("query the audit log: %w", err)
	}
	total, err := s.store.CountAudits(ctx, filter)
	if err != nil {
		return models.Page[models.Audit]{}, fmt.Errorf("count the audit log: %w", err)
	}
	counts, err := s.store.AuditFacets(ctx, schemas.AuditFacetsParams{
		Administrator: filter.Administrator, System: filter.System, Organizations: filter.Organizations, Actors: filter.Actors, Actions: filter.Actions,
		Targets: filter.Targets, Pattern: filter.Pattern, Since: filter.Since,
	})
	if err != nil {
		return models.Page[models.Audit]{}, fmt.Errorf("count the audit log by type: %w", err)
	}
	items := make([]models.Audit, 0, len(rows))
	for _, row := range rows {
		items = append(items, models.Audit{ID: row.ID, At: row.At, Organization: row.Organization, Actor: row.Actor, ActorName: row.ActorName, ActorEmail: row.ActorEmail,
			Action: row.Action, TargetType: row.TargetType, TargetID: row.TargetID, Details: unpack[any](row.Details), MemberName: row.MemberName, MemberEmail: row.MemberEmail})
	}
	facets := grouped(in, counts, func(row schemas.AuditFacetsRow) (string, string, int64) { return row.Field, row.Value, row.Count })
	return paged(w, items, total, facets), s.exported(ctx, audit{organization: viewer.Organization, actor: viewer, action: action}, w, len(items))
}

func (s *Services) AuditSummary(ctx context.Context, viewer domain.Viewer, in models.DaysInput) (models.AuditSummary, error) {
	if err := s.can(ctx, viewer, domain.AuditsRead, domain.Target{}); err != nil {
		return models.AuditSummary{}, err
	}
	name, err := s.timezone(ctx, s.store, viewer.Organization)
	if err != nil {
		return models.AuditSummary{}, err
	}
	return s.summarize(ctx, name, in.Days, false, viewer.Organization)
}

func (s *Services) SystemAuditSummary(ctx context.Context, viewer domain.Viewer, in models.DaysInput) (models.AuditSummary, error) {
	if err := operate(viewer); err != nil {
		return models.AuditSummary{}, err
	}
	return s.summarize(ctx, standard(), in.Days, true, "")
}

func (s *Services) summarize(ctx context.Context, name string, days int, system bool, organization string) (models.AuditSummary, error) {
	w, err := s.interval(name, days)
	if err != nil {
		return models.AuditSummary{}, err
	}
	rows, err := s.store.Tallies(ctx, schemas.TalliesParams{Bounds: w.period.Bounds(w.location, 1), System: system, Administrator: domain.Administrator, Organization: optional(organization)})
	if err != nil {
		return models.AuditSummary{}, fmt.Errorf("count the audit entries: %w", err)
	}
	summary := models.AuditSummary{Timezone: name, Range: w.span(), Actions: []models.ActionCount{}, Days: make([]models.DateCount, w.period.Days)}
	for i, day := range w.period.Dates() {
		summary.Days[i].Date = day.Format(time.DateOnly)
	}
	counts := map[string]int64{}
	for _, row := range rows {
		summary.Days[row.Bin-1].Count += row.Count
		summary.Total += row.Count
		counts[row.Action] += row.Count
		if int(row.Bin) == w.period.Days {
			summary.Today += row.Count
		}
		if row.Action == started || row.Action == switched {
			summary.Impersonations += row.Count
		}
	}
	for action, count := range counts {
		summary.Actions = append(summary.Actions, models.ActionCount{Action: action, Count: count})
	}
	slices.SortFunc(summary.Actions, func(a, b models.ActionCount) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Action, b.Action))
	})
	return summary, nil
}
