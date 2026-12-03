package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) GetMyReport(ctx context.Context, in *models.RangeInput) (*models.Output[models.Report], error) {
	return respond(h.services.MyReport(ctx, viewer(ctx), *in))
}

func (h *handlers) ListMySessions(ctx context.Context, in *models.SessionsInput) (*models.Output[models.SessionPage], error) {
	return respond(h.services.MySessions(ctx, viewer(ctx), *in))
}

func (h *handlers) GetKeyReport(ctx context.Context, in *models.RangeInput) (*models.Output[models.Report], error) {
	return respond(h.services.MyReport(ctx, caller(ctx), *in))
}

func (h *handlers) ListReportScopes(ctx context.Context, _ *struct{}) (*models.Output[models.Options], error) {
	return respond(h.services.Scopes(ctx, viewer(ctx)))
}

func (h *handlers) GetOrgOverview(ctx context.Context, in *models.ScopeRangeInput) (*models.Output[models.Overview], error) {
	return respond(h.services.Overview(ctx, viewer(ctx), *in))
}

func (h *handlers) ListOrgMembers(ctx context.Context, in *models.ScopeRangeInput) (*models.Output[models.Activities], error) {
	return respond(h.services.Activities(ctx, viewer(ctx), *in))
}

func (h *handlers) ListOrgUnits(ctx context.Context, in *models.ScopeRangeInput) (*models.Output[models.Breakdown], error) {
	return respond(h.services.Breakdown(ctx, viewer(ctx), *in))
}

func (h *handlers) ListOrgProjects(ctx context.Context, in *models.ProjectsReportInput) (*models.Output[models.Spendings], error) {
	return respond(h.services.Spendings(ctx, viewer(ctx), *in))
}

func (h *handlers) GetOrgList(ctx context.Context, in *models.ListInput) (*models.Output[models.List], error) {
	return respond(h.services.List(ctx, viewer(ctx), *in))
}

func (h *handlers) GetOrgMemberReport(ctx context.Context, in *models.MemberReportInput) (*models.Output[models.Report], error) {
	return respond(h.services.MemberReport(ctx, viewer(ctx), *in))
}

func (h *handlers) ListOrgMemberSessions(ctx context.Context, in *models.MemberSessionsInput) (*models.Output[models.SessionPage], error) {
	return respond(h.services.MemberSessions(ctx, viewer(ctx), *in))
}

func (h *handlers) ExportOrgReport(ctx context.Context, in *models.ExportInput) (*models.Export, error) {
	export, err := h.services.Export(ctx, viewer(ctx), *in)
	if err != nil {
		return nil, err
	}
	return &export, nil
}
