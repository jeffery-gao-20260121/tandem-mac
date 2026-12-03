package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) ListSystemOrganizations(ctx context.Context, _ *struct{}) (*models.Output[[]models.OrganizationSummary], error) {
	return respond(h.services.Organizations(ctx, viewer(ctx)))
}

func (h *handlers) CreateSystemOrganization(ctx context.Context, in *models.OrganizationRequest) (*models.Output[models.Organization], error) {
	organization, _, err := h.services.CreateOrganization(ctx, viewer(ctx), in.Body)
	return respond(organization, err)
}

func (h *handlers) UpdateSystemOrganization(ctx context.Context, in *models.OrganizationUpdate) (*models.Output[models.Organization], error) {
	return respond(h.services.UpdateOrganization(ctx, viewer(ctx), *in))
}

func (h *handlers) CreateOrganization(ctx context.Context, in *models.OrganizationRequest) (*models.Stored[models.Organization], error) {
	return stored(h.services.CreateOrganization(ctx, caller(ctx), in.Body))
}

func (h *handlers) UpdateOrganization(ctx context.Context, in *models.OrganizationUpdate) (*models.Output[models.Organization], error) {
	return respond(h.services.UpdateOrganization(ctx, caller(ctx), *in))
}

func (h *handlers) ListSystemOrganizationMembers(ctx context.Context, in *models.OrganizationPath) (*models.Output[[]models.Candidate], error) {
	return respond(h.services.Candidates(ctx, viewer(ctx), *in))
}
