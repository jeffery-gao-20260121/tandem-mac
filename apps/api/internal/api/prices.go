package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) ListSystemPrices(ctx context.Context, _ *struct{}) (*models.Output[[]models.Price], error) {
	return respond(h.services.Prices(ctx, viewer(ctx)))
}

func (h *handlers) SaveSystemPrice(ctx context.Context, in *models.PriceRequest) (*models.Stored[models.Price], error) {
	return stored(h.services.SavePrice(ctx, viewer(ctx), *in))
}

func (h *handlers) DeleteSystemPrice(ctx context.Context, in *models.PricePath) (*struct{}, error) {
	return nil, h.services.DeletePrice(ctx, viewer(ctx), *in)
}

func (h *handlers) ListUnpricedModels(ctx context.Context, _ *struct{}) (*models.Output[[]models.Unpriced], error) {
	return respond(h.services.Unpriced(ctx, viewer(ctx)))
}

func (h *handlers) RecomputeCosts(ctx context.Context, in *models.PeriodRequest) (*models.Output[models.Recomputation], error) {
	return respond(h.services.Recompute(ctx, viewer(ctx), in.Body))
}
