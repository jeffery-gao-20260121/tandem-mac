package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) ListUnits(ctx context.Context, _ *struct{}) (*models.Output[[]models.Unit], error) {
	return respond(h.services.Units(ctx, viewer(ctx)))
}

func (h *handlers) CreateUnit(ctx context.Context, in *models.UnitRequest) (*models.Output[models.Unit], error) {
	return respond(h.services.CreateUnit(ctx, viewer(ctx), in.Body))
}

func (h *handlers) UpdateUnit(ctx context.Context, in *models.UnitUpdate) (*models.Output[models.Unit], error) {
	return respond(h.services.UpdateUnit(ctx, viewer(ctx), *in))
}

func (h *handlers) DeleteUnit(ctx context.Context, in *models.UnitPath) (*struct{}, error) {
	return nil, h.services.DeleteUnit(ctx, viewer(ctx), *in)
}
