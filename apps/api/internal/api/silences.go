package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) ListAdminSilences(ctx context.Context, in *models.SilencesInput) (*models.Listing[models.Page[models.Silence]], error) {
	page, err := h.services.Silences(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "silences", err)
}
