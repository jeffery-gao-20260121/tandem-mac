package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) GetMyReport(ctx context.Context, in *models.RangeInput) (*models.Output[models.Report], error) {
	return respond(h.services.MyReport(ctx, viewer(ctx), *in))
}

func (h *handlers) ListMySessions(ctx context.Context, in *models.SessionsInput) (*models.Listing[models.SessionPage], error) {
	page, err := h.services.MySessions(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "sessions", err)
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

func (h *handlers) ListOrgMembers(ctx context.Context, in *models.ActivitiesInput) (*models.Listing[models.Activities], error) {
	page, err := h.services.Activities(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "report-members", err)
}

func (h *handlers) ListOrgUnits(ctx context.Context, in *models.BreakdownInput) (*models.Listing[models.Breakdown], error) {
	page, err := h.services.Breakdown(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "report-units", err)
}

func (h *handlers) ListOrgProjects(ctx context.Context, in *models.ProjectsReportInput) (*models.Listing[models.Spendings], error) {
	page, err := h.services.Spendings(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "report-projects", err)
}

func (h *handlers) ListOrgLabels(ctx context.Context, in *models.LabelsInput) (*models.Listing[models.Labeling], error) {
	page, err := h.services.Labels(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "report-labels", err)
}

func (h *handlers) GetOrgList(ctx context.Context, in *models.ListInput) (*models.Listing[models.List], error) {
	page, err := h.services.List(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "report-list-"+in.Kind, err)
}

func (h *handlers) GetOrgMemberReport(ctx context.Context, in *models.MemberReportInput) (*models.Output[models.Report], error) {
	return respond(h.services.MemberReport(ctx, viewer(ctx), *in))
}

func (h *handlers) ListOrgMemberSessions(ctx context.Context, in *models.MemberSessionsInput) (*models.Listing[models.SessionPage], error) {
	page, err := h.services.MemberSessions(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "sessions", err)
}
