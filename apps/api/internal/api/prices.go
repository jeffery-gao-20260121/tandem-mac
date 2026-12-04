package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) ListSystemPrices(ctx context.Context, in *models.PricesInput) (*models.Listing[models.Page[models.Price]], error) {
	page, err := h.services.Prices(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "prices", err)
}

func (h *handlers) SaveSystemPrice(ctx context.Context, in *models.PriceRequest) (*models.Stored[models.Price], error) {
	return stored(h.services.SavePrice(ctx, viewer(ctx), *in))
}

func (h *handlers) DeleteSystemPrice(ctx context.Context, in *models.PricePath) (*struct{}, error) {
	return nil, h.services.DeletePrice(ctx, viewer(ctx), *in)
}

func (h *handlers) ListUnpricedModels(ctx context.Context, in *models.UnpricedInput) (*models.Listing[models.Page[models.Unpriced]], error) {
	page, err := h.services.Unpriced(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "unpriced-models", err)
}

func (h *handlers) RecomputeCosts(ctx context.Context, in *models.PeriodRequest) (*models.Output[models.Recomputation], error) {
	return respond(h.services.Recompute(ctx, viewer(ctx), in.Body))
}
