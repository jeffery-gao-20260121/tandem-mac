package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) ListSystemOrganizations(ctx context.Context, in *models.OrganizationsInput) (*models.Listing[models.Page[models.OrganizationSummary]], error) {
	page, err := h.services.Organizations(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "organizations", err)
}

func (h *handlers) GetSystemOverview(ctx context.Context, in *models.DaysInput) (*models.Output[models.Platform], error) {
	return respond(h.services.Platform(ctx, viewer(ctx), *in))
}

func (h *handlers) CreateSystemOrganization(ctx context.Context, in *models.OrganizationRequest) (*models.Output[models.Organization], error) {
	return respond(h.services.CreateOrganization(ctx, viewer(ctx), in.Body))
}

func (h *handlers) UpdateSystemOrganization(ctx context.Context, in *models.OrganizationUpdate) (*models.Output[models.Organization], error) {
	return respond(h.services.UpdateOrganization(ctx, viewer(ctx), *in))
}

func (h *handlers) RegisterOrganization(ctx context.Context, in *models.OrganizationRegistrationRequest) (*models.Stored[models.Organization], error) {
	return stored(h.services.RegisterOrganization(ctx, caller(ctx), in.Body))
}

func (h *handlers) DeleteOrganization(ctx context.Context, in *models.OrganizationPath) (*struct{}, error) {
	return nil, h.services.DeleteOrganization(ctx, caller(ctx), *in)
}

func (h *handlers) UpdateOrganization(ctx context.Context, in *models.OrganizationUpdate) (*models.Output[models.Organization], error) {
	return respond(h.services.UpdateOrganization(ctx, caller(ctx), *in))
}

func (h *handlers) ListSystemOrganizationMembers(ctx context.Context, in *models.CandidatesInput) (*models.Listing[models.Page[models.Candidate]], error) {
	page, err := h.services.Candidates(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "candidates", err)
}
