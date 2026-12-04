package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) ListBindings(ctx context.Context, in *models.BindingsInput) (*models.Listing[models.Page[models.Binding]], error) {
	page, err := h.services.Bindings(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "bindings", err)
}

func (h *handlers) CreateBinding(ctx context.Context, in *models.BindingRequest) (*models.Output[models.Binding], error) {
	return respond(h.services.CreateBinding(ctx, viewer(ctx), in.Body))
}

func (h *handlers) DeleteBinding(ctx context.Context, in *models.BindingPath) (*struct{}, error) {
	return nil, h.services.DeleteBinding(ctx, viewer(ctx), *in)
}

func (h *handlers) ListPrincipals(ctx context.Context, in *models.PrincipalsInput) (*models.Listing[models.Page[models.Principal]], error) {
	page, err := h.services.Principals(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "principals", err)
}
