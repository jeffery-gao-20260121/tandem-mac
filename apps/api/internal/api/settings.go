package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) ListSettings(ctx context.Context, in *models.NodeInput) (*models.Output[[]models.Setting], error) {
	return respond(h.services.Settings(ctx, viewer(ctx), *in))
}

func (h *handlers) SetSetting(ctx context.Context, in *models.SettingRequest) (*models.Output[models.Setting], error) {
	return respond(h.services.SetSetting(ctx, viewer(ctx), *in))
}

func (h *handlers) ResetSetting(ctx context.Context, in *models.SettingPath) (*struct{}, error) {
	return nil, h.services.ResetSetting(ctx, viewer(ctx), *in)
}
