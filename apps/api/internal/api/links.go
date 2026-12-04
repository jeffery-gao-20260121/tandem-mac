package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) CreateLink(ctx context.Context, in *models.LinkPath) (*models.Output[models.Link], error) {
	return respond(h.services.CreateLink(ctx, caller(ctx), *in))
}

func (h *handlers) ListApplicationMembers(ctx context.Context, in *models.ApplicationMembersInput) (*models.Listing[models.Page[models.Member]], error) {
	page, err := h.services.ApplicationMembers(ctx, caller(ctx), *in)
	return listed(page, in.Format, "members", err)
}

func (h *handlers) RegisterMember(ctx context.Context, in *models.MemberRegistrationRequest) (*models.Stored[models.Member], error) {
	return stored(h.services.RegisterMember(ctx, caller(ctx), *in))
}

func (h *handlers) UpdateApplicationMember(ctx context.Context, in *models.MemberPatchRequest) (*models.Output[models.Member], error) {
	return respond(h.services.UpdateApplicationMember(ctx, caller(ctx), *in))
}
