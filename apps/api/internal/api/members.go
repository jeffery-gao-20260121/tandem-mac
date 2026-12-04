package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) ListMembers(ctx context.Context, in *models.MembersInput) (*models.Listing[models.Page[models.Member]], error) {
	page, err := h.services.Members(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "members", err)
}

func (h *handlers) SaveMember(ctx context.Context, in *models.MemberRequest) (*models.Stored[models.Member], error) {
	return stored(h.services.SaveMember(ctx, viewer(ctx), *in))
}

func (h *handlers) PreviewMemberImport(ctx context.Context, in *models.ImportRequest) (*models.Output[models.Import], error) {
	return respond(h.services.PreviewImport(ctx, viewer(ctx), in.Body))
}

func (h *handlers) ImportMembers(ctx context.Context, in *models.ImportRequest) (*models.Output[models.Import], error) {
	return respond(h.services.Import(ctx, viewer(ctx), in.Body))
}
