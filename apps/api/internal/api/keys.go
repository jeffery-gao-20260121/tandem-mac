package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) ListMyKeys(ctx context.Context, in *models.KeysInput) (*models.Listing[models.Page[models.Key]], error) {
	page, err := h.services.MyKeys(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "keys", err)
}

func (h *handlers) CreateMyKey(ctx context.Context, in *models.Request[models.UserKeyInput]) (*models.Secret[models.IssuedKey], error) {
	return secret(h.services.CreateMyKey(ctx, viewer(ctx), in.Body))
}

func (h *handlers) RevokeMyKey(ctx context.Context, in *models.KeyPath) (*struct{}, error) {
	return nil, h.services.RevokeMyKey(ctx, viewer(ctx), *in)
}

func (h *handlers) ListIamKeys(ctx context.Context, in *models.KeysInput) (*models.Listing[models.Page[models.Key]], error) {
	page, err := h.services.OrganizationKeys(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "keys", err)
}

func (h *handlers) CreateIamKey(ctx context.Context, in *models.Request[models.OrganizationKeyInput]) (*models.Secret[models.IssuedKey], error) {
	v := viewer(ctx)
	return secret(h.services.CreateOrganizationKey(ctx, v, models.OrganizationKeyRequest{OrganizationPath: models.OrganizationPath{Organization: v.Organization}, Body: in.Body}))
}

func (h *handlers) RevokeIamKey(ctx context.Context, in *models.KeyPath) (*struct{}, error) {
	return nil, h.services.RevokeOrganizationKey(ctx, viewer(ctx), *in)
}

func (h *handlers) ListSystemKeys(ctx context.Context, in *models.KeysInput) (*models.Listing[models.Page[models.Key]], error) {
	page, err := h.services.SystemKeys(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "system-keys", err)
}

func (h *handlers) CreateSystemKey(ctx context.Context, in *models.Request[models.SystemKeyInput]) (*models.Secret[models.IssuedKey], error) {
	return secret(h.services.CreateSystemKey(ctx, viewer(ctx), in.Body))
}

func (h *handlers) RevokeSystemKey(ctx context.Context, in *models.KeyPath) (*struct{}, error) {
	return nil, h.services.RevokeSystemKey(ctx, viewer(ctx), *in)
}

func (h *handlers) GetScim(ctx context.Context, _ *struct{}) (*models.Output[models.Sync], error) {
	return respond(h.services.Sync(ctx, viewer(ctx)))
}

func (h *handlers) StopScim(ctx context.Context, _ *struct{}) (*struct{}, error) {
	return nil, h.services.StopSync(ctx, viewer(ctx))
}

func (h *handlers) GetCaller(ctx context.Context, _ *struct{}) (*models.Output[models.Caller], error) {
	return &models.Output[models.Caller]{Body: h.services.Describe(caller(ctx))}, nil
}

func (h *handlers) CreateOrganizationKey(ctx context.Context, in *models.OrganizationKeyRequest) (*models.Secret[models.IssuedKey], error) {
	return secret(h.services.CreateOrganizationKey(ctx, caller(ctx), *in))
}

func (h *handlers) CreateMemberKey(ctx context.Context, in *models.MemberKeyRequest) (*models.Secret[models.IssuedKey], error) {
	return secret(h.services.CreateMemberKey(ctx, caller(ctx), *in))
}

func (h *handlers) RevokeKey(ctx context.Context, in *models.KeyPath) (*struct{}, error) {
	return nil, h.services.RevokeKey(ctx, caller(ctx), *in)
}
