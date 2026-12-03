package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) ListBindings(ctx context.Context, in *models.BindingsInput) (*models.Output[[]models.Binding], error) {
	return respond(h.services.Bindings(ctx, viewer(ctx), *in))
}

func (h *handlers) CreateBinding(ctx context.Context, in *models.BindingRequest) (*models.Output[models.Binding], error) {
	return respond(h.services.CreateBinding(ctx, viewer(ctx), in.Body))
}

func (h *handlers) DeleteBinding(ctx context.Context, in *models.BindingPath) (*struct{}, error) {
	return nil, h.services.DeleteBinding(ctx, viewer(ctx), *in)
}

func (h *handlers) ListPrincipals(ctx context.Context, in *models.PrincipalsInput) (*models.Output[[]models.Principal], error) {
	return respond(h.services.Principals(ctx, viewer(ctx), *in))
}
