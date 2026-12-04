package services

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

func (s *Services) Organizations(ctx context.Context, viewer domain.Viewer, in models.OrganizationsInput) (models.Page[models.OrganizationSummary], error) {
	return organizationCatalog.browse(ctx, s, browsing{viewer: viewer, input: in, action: "system.organizations.export"}, func() ([]models.OrganizationSummary, error) {
		if err := operate(viewer); err != nil {
			return nil, err
		}
		w, err := s.interval(standard(), in.Days)
		if err != nil {
			return nil, err
		}
		rows, err := s.store.Organizations(ctx)
		if err != nil {
			return nil, fmt.Errorf("list organizations: %w", err)
		}
		current, err := s.consume(ctx, w.period.Window(w.location))
		if err != nil {
			return nil, err
		}
		previous, err := s.consume(ctx, w.period.Prior(w.now, w.location))
		if err != nil {
			return nil, err
		}
		list := make([]models.OrganizationSummary, 0, len(rows))
		for _, row := range rows {
			list = append(list, models.OrganizationSummary{
				Organization: models.Organization{ID: row.ID, Name: row.Name, ExternalID: row.ExternalID, Active: row.Active},
				Members:      row.Members,
				Usage:        current[row.ID],
				Previous:     previous[row.ID],
				Seen:         row.Seen,
			})
		}
		return list, nil
	})
}

func (s *Services) CreateOrganization(ctx context.Context, actor domain.Actor, in models.OrganizationInput) (models.Organization, bool, error) {
	if err := s.can(ctx, actor, domain.Organizations, domain.Target{}); err != nil {
		return models.Organization{}, false, err
	}
	admin := strings.ToLower(strings.TrimSpace(in.Admin))
	if admin != "" && !domain.ValidEmail(admin) {
		return models.Organization{}, false, domain.Invalid(fmt.Sprintf("%q is not an email address", in.Admin))
	}
	_, website := actor.(domain.Viewer)
	var result schemas.Organization
	created := false
	err := s.store.Transact(ctx, func(q schemas.Querier) error {
		row, err := q.CreateOrganization(ctx, schemas.CreateOrganizationParams{Name: in.Name, ExternalID: optional(in.ExternalID)})
		if repositories.Missing(err) {
			if website {
				return domain.Conflict("An organization with this external ID already exists")
			}
			result, err = q.OrganizationByExternalID(ctx, optional(in.ExternalID))
			return err
		}
		if err != nil {
			return err
		}
		result, created = row, true
		if err := record(ctx, q, audit{organization: row.ID, actor: actor, action: "system.organizations.create", kind: "organization", target: row.ID, details: in}); err != nil || admin == "" {
			return err
		}
		return s.appoint(ctx, q, actor, row.ID, admin)
	})
	if err != nil {
		return models.Organization{}, false, fmt.Errorf("create the organization: %w", err)
	}
	return company(result), created, nil
}

func (s *Services) UpdateOrganization(ctx context.Context, actor domain.Actor, in models.OrganizationUpdate) (models.Organization, error) {
	if err := s.can(ctx, actor, domain.Organizations, domain.Target{}); err != nil {
		return models.Organization{}, err
	}
	var result schemas.Organization
	err := s.store.Transact(ctx, func(q schemas.Querier) error {
		row, err := q.UpdateOrganization(ctx, schemas.UpdateOrganizationParams{ID: in.Organization, Name: in.Body.Name, Active: in.Body.Active})
		if repositories.Missing(err) {
			return domain.Missing("Organization not found")
		}
		if err != nil {
			return err
		}
		result = row
		return record(ctx, q, audit{organization: row.ID, actor: actor, action: "system.organizations.update", kind: "organization", target: row.ID, details: in.Body})
	})
	if err != nil {
		return models.Organization{}, fmt.Errorf("update the organization: %w", err)
	}
	return company(result), nil
}

func (s *Services) appoint(ctx context.Context, q schemas.Querier, actor domain.Actor, organization, email string) error {
	timezone, err := s.timezone(ctx, q, organization)
	if err != nil {
		return err
	}
	writer := domain.WriterWebsite
	if _, application := actor.(domain.Key); application {
		writer = domain.WriterApplication
	}
	entry := schemas.SaveMemberParams{Organization: organization, Email: email, Name: email[:strings.Index(email, "@")], Timezone: timezone, Account: schemas.AccountNone,
		Status: schemas.StatusActive, Source: domain.Catalog.Writes(writer).Name, Attributes: pack(map[string]string{})}
	if err := s.save(ctx, q, &effects{q: q}, change{actor: actor, entry: entry}); err != nil {
		return err
	}
	return s.promote(ctx, q, actor, organization, email, true)
}

func company(row schemas.Organization) models.Organization {
	return models.Organization{ID: row.ID, Name: row.Name, ExternalID: row.ExternalID, Active: row.Active}
}

func (s *Services) Candidates(ctx context.Context, viewer domain.Viewer, in models.CandidatesInput) (models.Page[models.Candidate], error) {
	return candidateCatalog.browse(ctx, s, browsing{viewer: viewer, input: in, action: "system.organizations.export"}, func() ([]models.Candidate, error) {
		if err := operate(viewer); err != nil {
			return nil, err
		}
		if _, err := s.store.Organization(ctx, in.Organization); repositories.Missing(err) {
			return nil, domain.Missing("Organization not found")
		} else if err != nil {
			return nil, fmt.Errorf("find the organization: %w", err)
		}
		active := schemas.StatusActive
		members, err := s.list(ctx, in.Organization, schemas.MembersParams{Whole: true, Status: &active})
		if err != nil {
			return nil, err
		}
		admins, err := s.store.Administrators(ctx, schemas.AdministratorsParams{Organization: in.Organization, Role: domain.RoleAdmin})
		if err != nil {
			return nil, fmt.Errorf("list the organization admins: %w", err)
		}
		candidates := make([]models.Candidate, 0, len(members))
		for _, m := range members {
			candidates = append(candidates, models.Candidate{Email: m.Email, Name: m.Name, Unit: m.Unit, Admin: slices.Contains(admins, m.Email)})
		}
		slices.SortStableFunc(candidates, func(a, b models.Candidate) int {
			switch {
			case a.Admin == b.Admin:
				return 0
			case a.Admin:
				return -1
			}
			return 1
		})
		return candidates, nil
	})
}

var organizationCatalog = catalog[models.OrganizationSummary]{
	key: func(o models.OrganizationSummary) string { return o.ID },
	sorts: map[string]func(models.OrganizationSummary) any{
		"name":    func(o models.OrganizationSummary) any { return o.Name },
		"members": func(o models.OrganizationSummary) any { return o.Members },
		"users":   func(o models.OrganizationSummary) any { return o.Usage.Users },
		"turns":   func(o models.OrganizationSummary) any { return o.Usage.Turns },
		"tokens":  func(o models.OrganizationSummary) any { return o.Usage.Tokens },
		"cost":    func(o models.OrganizationSummary) any { return o.Usage.Cost },
		"seen_at": func(o models.OrganizationSummary) any { return o.Seen },
	},
	filters: map[string]func(models.OrganizationSummary) []string{
		"active": func(o models.OrganizationSummary) []string { return one(strconv.FormatBool(o.Active)) },
	},
	search: []func(models.OrganizationSummary) string{
		func(o models.OrganizationSummary) string { return o.Name },
		func(o models.OrganizationSummary) string { return plain(o.ExternalID) },
	},
}

var candidateCatalog = catalog[models.Candidate]{
	key: func(c models.Candidate) string { return c.Email },
	sorts: map[string]func(models.Candidate) any{
		"name":  func(c models.Candidate) any { return c.Name },
		"email": func(c models.Candidate) any { return c.Email },
	},
	filters: map[string]func(models.Candidate) []string{
		"admin": func(c models.Candidate) []string { return one(strconv.FormatBool(c.Admin)) },
	},
	search: []func(models.Candidate) string{
		func(c models.Candidate) string { return c.Name },
		func(c models.Candidate) string { return c.Email },
	},
}
