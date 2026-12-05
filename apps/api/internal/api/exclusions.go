package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) ListSystemExclusions(ctx context.Context, in *models.ExclusionsInput) (*models.Listing[models.Page[models.Exclusion]], error) {
	page, err := h.services.Exclusions(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "exclusions", err)
}

func (h *handlers) CreateSystemExclusion(ctx context.Context, in *models.Request[models.ExclusionInput]) (*models.Output[models.Exclusion], error) {
	return respond(h.services.CreateExclusion(ctx, viewer(ctx), in.Body))
}

func (h *handlers) DeleteSystemExclusion(ctx context.Context, in *models.ExclusionPath) (*struct{}, error) {
	return nil, h.services.DeleteExclusion(ctx, viewer(ctx), *in)
}
