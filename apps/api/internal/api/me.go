package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) GetMe(ctx context.Context, _ *struct{}) (*models.Output[models.Me], error) {
	return respond(h.services.Me(ctx, viewer(ctx)))
}

func (h *handlers) GetMyPermissions(ctx context.Context, _ *struct{}) (*models.Output[models.Permissions], error) {
	return respond(h.services.Permissions(ctx, viewer(ctx)))
}

func (h *handlers) SwitchOrganization(ctx context.Context, in *models.SwitchRequest) (*models.MeOutput, error) {
	entered, err := h.services.Switch(ctx, viewer(ctx), in.Body)
	if err != nil {
		return nil, err
	}
	return h.enter(ctx, entered)
}

func (h *handlers) LeaveOrganization(ctx context.Context, _ *struct{}) (*models.MeOutput, error) {
	left, err := h.services.Leave(ctx, viewer(ctx))
	if err != nil {
		return nil, err
	}
	return h.enter(ctx, left)
}

func (h *handlers) GetMyConfig(ctx context.Context, _ *struct{}) (*models.Output[models.Config], error) {
	return respond(h.services.MyConfig(ctx, viewer(ctx)))
}

func (h *handlers) enter(ctx context.Context, v domain.Viewer) (*models.MeOutput, error) {
	issued, err := h.issue(v)
	if err != nil {
		return nil, err
	}
	me, err := h.services.Me(ctx, v)
	if err != nil {
		return nil, err
	}
	return &models.MeOutput{Cookie: issued, Body: me}, nil
}
