package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) ListProjects(ctx context.Context, in *models.ProjectsInput) (*models.Listing[models.Page[models.Project]], error) {
	page, err := h.services.Projects(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "projects", err)
}

func (h *handlers) CreateProject(ctx context.Context, in *models.ProjectRequest) (*models.Output[models.Project], error) {
	return respond(h.services.CreateProject(ctx, viewer(ctx), in.Body))
}

func (h *handlers) UpdateProject(ctx context.Context, in *models.ProjectUpdate) (*models.Output[models.Project], error) {
	return respond(h.services.UpdateProject(ctx, viewer(ctx), *in))
}

func (h *handlers) SaveProjectRules(ctx context.Context, in *models.RulesRequest) (*models.Output[models.Project], error) {
	return respond(h.services.SaveRules(ctx, viewer(ctx), *in))
}
