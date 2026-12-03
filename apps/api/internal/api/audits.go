package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) ListAudits(ctx context.Context, in *models.AuditInput) (*models.Output[models.AuditPage], error) {
	return respond(h.services.Audits(ctx, viewer(ctx), *in))
}

func (h *handlers) ListSystemAudits(ctx context.Context, in *models.SystemAuditInput) (*models.Output[models.AuditPage], error) {
	return respond(h.services.SystemAudits(ctx, viewer(ctx), *in))
}
