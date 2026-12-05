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

func (s *Services) CreateOrganization(ctx context.Context, viewer domain.Viewer, in models.OrganizationInput) (models.Organization, error) {
	if err := s.can(ctx, viewer, domain.Organizations, domain.Target{}); err != nil {
		return models.Organization{}, err
	}
	admin := strings.ToLower(strings.TrimSpace(in.Admin))
	if admin != "" && !domain.ValidEmail(admin) {
		return models.Organization{}, domain.Invalid(fmt.Sprintf("%q is not an email address", in.Admin))
	}
	var result schemas.Organization
	err := s.store.Transact(ctx, func(q schemas.Querier) error {
		row, err := q.CreateOrganization(ctx, schemas.CreateOrganizationParams{Name: in.Name, ExternalID: optional(in.ExternalID)})
		if repositories.Missing(err) {
			return domain.Conflict("An organization with this external ID already exists")
		}
		if err != nil {
			return err
		}
		result = row
		if err := record(ctx, q, audit{organization: row.ID, actor: viewer, action: "system.organizations.create", kind: "organization", target: row.ID, details: in}); err != nil || admin == "" {
			return err
		}
		return s.appoint(ctx, q, viewer, row.ID, admin)
	})
	if err != nil {
		return models.Organization{}, fmt.Errorf("create the organization: %w", err)
	}
	return company(result), nil
}

func (s *Services) RegisterOrganization(ctx context.Context, key domain.Key, in models.OrganizationRegistration) (models.Organization, bool, error) {
	if err := s.can(ctx, key, domain.Organizations, domain.Target{}); err != nil {
		return models.Organization{}, false, err
	}
	name, external := strings.TrimSpace(in.Name), strings.TrimSpace(in.ExternalID)
	if name == "" || external == "" {
		return models.Organization{}, false, domain.Invalid("The name and the external_id are required")
	}
	var result schemas.Organization
	created := false
	err := s.store.Transact(ctx, func(q schemas.Querier) error {
		row, err := q.CreateOrganization(ctx, schemas.CreateOrganizationParams{Name: name, ExternalID: &external})
		if err == nil {
			result, created = row, true
			return record(ctx, q, audit{organization: row.ID, actor: key, action: "system.organizations.create", kind: "organization", target: row.ID, details: in})
		}
		if !repositories.Missing(err) {
			return err
		}
		if result, err = q.OrganizationByExternalID(ctx, &external); err != nil || result.Name == name {
			return err
		}
		if result, err = q.UpdateOrganization(ctx, schemas.UpdateOrganizationParams{ID: result.ID, Name: &name}); err != nil {
			return err
		}
		return record(ctx, q, audit{organization: result.ID, actor: key, action: "system.organizations.update", kind: "organization", target: result.ID, details: map[string]string{"name": name}})
	})
	if err != nil {
		return models.Organization{}, false, fmt.Errorf("register the organization: %w", err)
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

func (s *Services) DeleteOrganization(ctx context.Context, actor domain.Actor, in models.OrganizationPath) error {
	if err := s.can(ctx, actor, domain.Erasure, domain.Target{}); err != nil {
		return err
	}
	if _, err := s.store.Organization(ctx, in.Organization); repositories.Missing(err) {
		return domain.Missing("Organization not found")
	} else if err != nil {
		return fmt.Errorf("find the organization: %w", err)
	}
	members, err := s.store.OrganizationMembers(ctx, in.Organization)
	if err != nil {
		return fmt.Errorf("list the members of the organization: %w", err)
	}
	traces := 0
	for _, member := range members {
		erased, err := s.erase(ctx, member)
		if err != nil {
			return fmt.Errorf("delete the conversations of %s: %w", member, err)
		}
		traces += erased
	}
	var e effects
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		counts := map[string]any{"traces": traces}
		for _, step := range []struct {
			table string
			erase func(context.Context, string) (int64, error)
		}{
			{"links", q.EraseLinks}, {"devices", q.EraseDevices}, {"sessions", q.EraseSessions}, {"session_events", q.EraseSessionEvents},
			{"shares", q.EraseShares}, {"deletions", q.EraseDeletions}, {"silences", q.EraseSilences},
		} {
			count, err := step.erase(ctx, in.Organization)
			if err != nil {
				return fmt.Errorf("delete the %s: %w", step.table, err)
			}
			counts[step.table] = count
		}
		if e.revoked, err = q.EraseTokens(ctx, in.Organization); err != nil {
			return fmt.Errorf("delete the tokens: %w", err)
		}
		if e.keys, err = q.EraseKeys(ctx, in.Organization); err != nil {
			return fmt.Errorf("delete the keys: %w", err)
		}
		counts["tokens"], counts["keys"] = len(e.revoked), len(e.keys)
		for _, step := range []struct {
			table string
			erase func(context.Context, string) (int64, error)
		}{
			{"bindings", q.EraseBindings}, {"settings", q.EraseSettings}, {"roles", q.EraseRoles}, {"reattributions", q.EraseReattributions},
			{"rules", q.EraseRules}, {"projects", q.EraseProjects}, {"memberships", q.EraseMemberships}, {"groups", q.EraseGroups},
			{"members", q.EraseMembers}, {"units", q.EraseUnits}, {"exclusions", q.EraseExclusions},
		} {
			count, err := step.erase(ctx, in.Organization)
			if err != nil {
				return fmt.Errorf("delete the %s: %w", step.table, err)
			}
			counts[step.table] = count
		}
		if err := q.RetireOrganization(ctx, in.Organization); err != nil {
			return err
		}
		return record(ctx, q, audit{organization: in.Organization, actor: actor, action: "system.organizations.delete", kind: "organization", target: in.Organization, details: counts})
	})
	if err != nil {
		return fmt.Errorf("delete the organization data: %w", err)
	}
	s.evict(&e)
	return nil
}

func (s *Services) appoint(ctx context.Context, q schemas.Querier, actor domain.Actor, organization, email string) error {
	timezone, err := s.timezone(ctx, q, organization)
	if err != nil {
		return err
	}
	manual := domain.Catalog.Writes(domain.WriterWebsite).Name
	entry := schemas.SaveMemberParams{Organization: organization, Email: email, Name: email[:strings.Index(email, "@")], Timezone: timezone, Account: schemas.AccountNone,
		Status: schemas.StatusActive, Source: manual, Attributes: pack(map[string]string{})}
	id, err := s.save(ctx, q, &effects{q: q}, change{actor: actor, entry: entry})
	if err != nil {
		return err
	}
	return s.bind(ctx, assignment{q: q, actor: actor, organization: organization, member: id, source: manual}, domain.RoleAdmin)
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
			candidates = append(candidates, models.Candidate{ID: m.ID, Email: m.Email, Name: m.Name, Unit: m.Unit, Admin: slices.Contains(admins, m.ID)})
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
	key: func(c models.Candidate) string { return c.ID },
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
