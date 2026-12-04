package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) CreateMyDeletionRequest(ctx context.Context, _ *struct{}) (*models.Stored[models.Deletion], error) {
	return stored(h.services.RequestDeletion(ctx, viewer(ctx)))
}

func (h *handlers) GetMyDeletionRequest(ctx context.Context, _ *struct{}) (*models.Output[models.Deletion], error) {
	return respond(h.services.MyDeletion(ctx, viewer(ctx)))
}

func (h *handlers) ListAdminDeletions(ctx context.Context, in *models.DeletionsInput) (*models.Listing[models.Page[models.Deletion]], error) {
	page, err := h.services.Deletions(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "deletions", err)
}

func (h *handlers) ResolveAdminDeletion(ctx context.Context, in *models.DeletionUpdate) (*models.Output[models.Deletion], error) {
	return respond(h.services.ResolveDeletion(ctx, viewer(ctx), *in))
}
