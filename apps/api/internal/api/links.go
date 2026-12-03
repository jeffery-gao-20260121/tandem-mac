package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) CreateLink(ctx context.Context, in *models.LinkPath) (*models.Output[models.Link], error) {
	return respond(h.services.CreateLink(ctx, caller(ctx), *in))
}

func (h *handlers) SaveApplicationMember(ctx context.Context, in *models.ApplicationMemberRequest) (*models.Stored[models.Member], error) {
	return stored(h.services.SaveApplicationMember(ctx, caller(ctx), *in))
}
