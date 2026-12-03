package services

import (
	"context"
	"encoding/json"
	"fmt"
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
		details = impersonated(details, viewer.Email)
	}
	if details != nil {
		entry.Details = pack(details)
	}
	if err := q.Record(ctx, entry); err != nil {
		return fmt.Errorf("record the audit entry: %w", err)
	}
	return nil
}

func impersonated(details any, member string) map[string]any {
	merged := map[string]any{}
	if details != nil {
		_ = json.Unmarshal(pack(details), &merged)
	}
	if merged == nil {
		merged = map[string]any{}
	}
	merged["member"] = member
	return merged
}

func (s *Services) Audits(ctx context.Context, viewer domain.Viewer, in models.AuditInput) (models.AuditPage, error) {
	if err := s.can(ctx, viewer, domain.AuditsRead, domain.Target{}); err != nil {
		return models.AuditPage{}, err
	}
	return s.audits(ctx, false, viewer.Organization, in)
}

func (s *Services) SystemAudits(ctx context.Context, viewer domain.Viewer, in models.SystemAuditInput) (models.AuditPage, error) {
	if err := operate(viewer); err != nil {
		return models.AuditPage{}, err
	}
	return s.audits(ctx, true, in.Organization, in.AuditInput)
}

func (s *Services) audits(ctx context.Context, system bool, organization string, in models.AuditInput) (models.AuditPage, error) {
	rows, err := s.store.Audits(ctx, schemas.AuditsParams{
		Administrator: domain.Administrator,
		System:        system,
		Organization:  optional(organization),
		Actor:         optional(in.Actor),
		Action:        optional(in.Action),
		Target:        optional(in.Target),
		Since:         s.now().Add(-time.Duration(in.Days) * 24 * time.Hour),
		Skip:          int64((in.Page - 1) * domain.PageSize),
		Size:          domain.PageSize,
	})
	if err != nil {
		return models.AuditPage{}, fmt.Errorf("query the audit log: %w", err)
	}
	page := models.AuditPage{Audits: make([]models.Audit, 0, len(rows))}
	for _, row := range rows {
		page.Total = row.Total
		page.Audits = append(page.Audits, models.Audit{ID: row.ID, At: row.At, Organization: row.Organization, Actor: row.Actor, Action: row.Action,
			TargetType: row.TargetType, TargetID: row.TargetID, Details: unpack(row.Details)})
	}
	return page, nil
}
