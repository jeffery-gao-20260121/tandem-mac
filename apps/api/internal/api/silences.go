package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) ListAdminSilences(ctx context.Context, _ *struct{}) (*models.Output[[]models.Silence], error) {
	return respond(h.services.Silences(ctx, viewer(ctx)))
}
