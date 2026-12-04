package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) ListRoles(ctx context.Context, in *models.RolesInput) (*models.Listing[models.Page[models.Role]], error) {
	page, err := h.services.Roles(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "roles", err)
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
