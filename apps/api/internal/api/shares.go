package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) CreateShare(ctx context.Context, in *models.ShareRequest) (*models.Output[models.Delivery], error) {
	return respond(h.services.Share(ctx, holder(ctx), in.Body))
}

func (h *handlers) ListReceivedShares(ctx context.Context, in *models.SharesInput) (*models.Listing[models.Page[models.Share]], error) {
	page, err := h.services.ReceivedShares(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "received-shares", err)
}

func (h *handlers) GetReceivedShare(ctx context.Context, in *models.SharePath) (*models.Output[models.ShareDetail], error) {
	return respond(h.services.OpenShare(ctx, viewer(ctx), *in))
}

func (h *handlers) ListSentShares(ctx context.Context, in *models.SharesInput) (*models.Listing[models.Page[models.Share]], error) {
	page, err := h.services.SentShares(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "sent-shares", err)
}

func (h *handlers) WithdrawSentShare(ctx context.Context, in *models.SharePath) (*struct{}, error) {
	return nil, h.services.WithdrawShare(ctx, viewer(ctx), *in)
}
