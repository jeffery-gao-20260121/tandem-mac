package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) ListSystemPrices(ctx context.Context, in *models.PricesInput) (*models.Listing[models.Page[models.Price]], error) {
	page, err := h.services.Prices(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "prices", err)
}

func (h *handlers) RecomputeCosts(ctx context.Context, in *models.PeriodRequest) (*models.Output[models.Recomputation], error) {
	return respond(h.services.Recompute(ctx, viewer(ctx), in.Body))
}
