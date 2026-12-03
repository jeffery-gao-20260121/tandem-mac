package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) GetRegistry(_ context.Context, _ *struct{}) (*models.Output[models.Registry], error) {
	return &models.Output[models.Registry]{Body: h.services.Registry()}, nil
}
