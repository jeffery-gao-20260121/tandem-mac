package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) ListGroups(ctx context.Context, _ *struct{}) (*models.Output[[]models.Group], error) {
	return respond(h.services.Groups(ctx, viewer(ctx)))
}

func (h *handlers) CreateGroup(ctx context.Context, in *models.GroupRequest) (*models.Output[models.Group], error) {
	return respond(h.services.CreateGroup(ctx, viewer(ctx), in.Body))
}

func (h *handlers) RenameGroup(ctx context.Context, in *models.GroupUpdate) (*models.Output[models.Group], error) {
	return respond(h.services.RenameGroup(ctx, viewer(ctx), *in))
}

func (h *handlers) DeleteGroup(ctx context.Context, in *models.GroupPath) (*struct{}, error) {
	return nil, h.services.DeleteGroup(ctx, viewer(ctx), *in)
}

func (h *handlers) AddGroupMember(ctx context.Context, in *models.GroupMemberPath) (*models.Output[models.Group], error) {
	return respond(h.services.AddGroupMember(ctx, viewer(ctx), *in))
}

func (h *handlers) RemoveGroupMember(ctx context.Context, in *models.GroupMemberPath) (*struct{}, error) {
	return nil, h.services.RemoveGroupMember(ctx, viewer(ctx), *in)
}
