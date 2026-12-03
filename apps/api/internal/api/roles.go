package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) ListRoles(ctx context.Context, _ *struct{}) (*models.Output[[]models.Role], error) {
	return respond(h.services.Roles(ctx, viewer(ctx)))
}

func (h *handlers) CreateRole(ctx context.Context, in *models.RoleRequest) (*models.Output[models.Role], error) {
	return respond(h.services.CreateRole(ctx, viewer(ctx), in.Body))
}

func (h *handlers) UpdateRole(ctx context.Context, in *models.RoleUpdate) (*models.Output[models.Role], error) {
	return respond(h.services.UpdateRole(ctx, viewer(ctx), *in))
}

func (h *handlers) DeleteRole(ctx context.Context, in *models.RolePath) (*struct{}, error) {
	return nil, h.services.DeleteRole(ctx, viewer(ctx), *in)
}
