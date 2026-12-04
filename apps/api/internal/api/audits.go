package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) ListAudits(ctx context.Context, in *models.AuditInput) (*models.Listing[models.Page[models.Audit]], error) {
	page, err := h.services.Audits(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "audits", err)
}

func (h *handlers) GetAuditSummary(ctx context.Context, in *models.DaysInput) (*models.Output[models.AuditSummary], error) {
	return respond(h.services.AuditSummary(ctx, viewer(ctx), *in))
}

func (h *handlers) GetSystemAuditSummary(ctx context.Context, in *models.DaysInput) (*models.Output[models.AuditSummary], error) {
	return respond(h.services.SystemAuditSummary(ctx, viewer(ctx), *in))
}

func (h *handlers) ListSystemAudits(ctx context.Context, in *models.SystemAuditInput) (*models.Listing[models.Page[models.Audit]], error) {
	page, err := h.services.SystemAudits(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "system-audits", err)
}
