package services

import (
	"context"
	"fmt"
	"slices"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

const (
	started  = "system.impersonations.start"
	switched = "system.impersonations.switch"
	stopped  = "system.impersonations.stop"
)

func (s *Services) Validate(ctx context.Context, viewer domain.Viewer) error {
	switch {
	case s.now().Sub(viewer.Started) > domain.SessionLifetime,
		!viewer.Admin && viewer.Email == "",
		(viewer.Organization == "") != (viewer.Member == ""),
		viewer.Confined && viewer.Organization == "":
		return domain.ErrInvalid
	case viewer.Admin || viewer.Organization == "":
		return nil
	}
	email, err := s.store.Admitted(ctx, schemas.AdmittedParams{Organization: viewer.Organization, ID: viewer.Member})
	if repositories.Missing(err) || err == nil && email != viewer.Email {
		return domain.ErrInvalid
	}
	if err != nil {
		return fmt.Errorf("check the session: %w", err)
	}
	return nil
}

func (s *Services) Me(ctx context.Context, viewer domain.Viewer) (models.Me, error) {
	me := models.Me{Admin: viewer.Admin, Confined: viewer.Confined, Permissions: []models.Access{}}
	if !viewer.Admin {
		me.Email = optional(viewer.Email)
	}
	if viewer.Key != nil {
		me.Key = new(s.Describe(*viewer.Key))
	}
	organizations, err := s.enterable(ctx, viewer)
	if err != nil {
		return me, err
	}
	me.Organizations = organizations
	for _, item := range organizations {
		if item.ID == viewer.Organization {
			me.Organization = &item
		}
	}
	if viewer.Organization == "" {
		return me, nil
	}
	if viewer.Member != "" {
		members, err := s.list(ctx, viewer.Organization, schemas.MembersParams{Whole: true, ID: &viewer.Member})
		if err != nil {
			return me, err
		}
		if len(members) > 0 {
			me.Member = &members[0]
		}
	}
	me.Permissions, err = s.held(ctx, viewer)
	return me, err
}

func (s *Services) Switch(ctx context.Context, viewer domain.Viewer, in models.Switch) (domain.Viewer, error) {
	switch {
	case viewer.Confined:
		return viewer, domain.Forbidden("This session is confined to its organization")
	case !viewer.Admin && in.Member != "":
		return viewer, domain.Forbidden("Only the administrator can impersonate a member")
	case viewer.Admin && in.Member == "":
		return viewer, domain.Invalid("The administrator enters an organization by impersonating one of its active members: give member")
	}
	if !viewer.Admin {
		rows, err := s.store.Admissions(ctx, viewer.Email)
		if err != nil {
			return viewer, fmt.Errorf("list the organizations of %s: %w", viewer.Email, err)
		}
		index := slices.IndexFunc(rows, func(row schemas.AdmissionsRow) bool { return row.ID == in.Organization })
		if index < 0 {
			return viewer, domain.Forbidden("You cannot enter this organization")
		}
		viewer.Organization, viewer.Member = in.Organization, rows[index].Member
		return viewer, nil
	}
	if _, err := s.store.Organization(ctx, in.Organization); repositories.Missing(err) {
		return viewer, domain.Forbidden("You cannot enter this organization")
	} else if err != nil {
		return viewer, fmt.Errorf("find the organization: %w", err)
	}
	member, err := s.member(ctx, in.Organization, in.Member)
	if err != nil {
		return viewer, err
	}
	if member.Member.Status != schemas.StatusActive {
		return viewer, domain.Reason{Kind: domain.ErrInactive, Message: "Only active members can be impersonated"}
	}
	previous := viewer
	viewer.Organization, viewer.Member = in.Organization, member.Member.ID
	entries := []audit{{organization: viewer.Organization, actor: viewer, action: started, kind: "member", target: viewer.Member}}
	switch {
	case previous.Impersonating() && previous.Organization == viewer.Organization:
		entries[0].action, entries[0].details = switched, map[string]string{"previous": previous.Member}
	case previous.Impersonating():
		entries = append([]audit{stopping(previous)}, entries...)
	}
	return viewer, s.store.Transact(ctx, func(q schemas.Querier) error {
		for _, entry := range entries {
			if err := record(ctx, q, entry); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Services) Leave(ctx context.Context, viewer domain.Viewer) (domain.Viewer, error) {
	if viewer.Confined {
		return viewer, domain.Forbidden("This session is confined to its organization")
	}
	left := viewer
	viewer.Organization, viewer.Member = "", ""
	if !left.Impersonating() {
		return viewer, nil
	}
	return viewer, record(ctx, s.store, stopping(left))
}

func stopping(viewer domain.Viewer) audit {
	return audit{organization: viewer.Organization, actor: viewer, action: stopped, kind: "member", target: viewer.Member}
}

func (s *Services) enterable(ctx context.Context, viewer domain.Viewer) ([]models.Organization, error) {
	organizations := []models.Organization{}
	if viewer.Admin {
		rows, err := s.store.Organizations(ctx)
		if err != nil {
			return nil, fmt.Errorf("list organizations: %w", err)
		}
		for _, row := range rows {
			organizations = append(organizations, models.Organization{ID: row.ID, Name: row.Name, ExternalID: row.ExternalID, Active: row.Active})
		}
		return organizations, nil
	}
	if viewer.Key != nil {
		row, err := s.store.Organization(ctx, viewer.Organization)
		if err != nil {
			return nil, fmt.Errorf("find the organization of the key: %w", err)
		}
		return append(organizations, company(row)), nil
	}
	rows, err := s.store.Admissions(ctx, viewer.Email)
	if err != nil {
		return nil, fmt.Errorf("list the organizations of %s: %w", viewer.Email, err)
	}
	for _, row := range rows {
		if !viewer.Confined || row.ID == viewer.Organization {
			organizations = append(organizations, models.Organization{ID: row.ID, Name: row.Name, ExternalID: row.ExternalID, Active: row.Active})
		}
	}
	return organizations, nil
}

func (s *Services) held(ctx context.Context, viewer domain.Viewer) ([]models.Access, error) {
	entitlements, err := s.entitlements(ctx, viewer)
	if viewer.Key != nil && viewer.Member != "" {
		entitlements, err = s.entitle(ctx, viewer.Organization, viewer.Member)
	}
	if err != nil {
		return nil, err
	}
	tree, err := s.tree(ctx, viewer.Organization)
	if err != nil {
		return nil, err
	}
	result := []models.Access{}
	for _, permission := range domain.Catalog.Permissions {
		scopes := []string{}
		for _, g := range entitlements {
			if !slices.Contains(g.Permissions, permission.Name) || viewer.Key != nil && !viewer.Key.Uses(permission.Name, g.Scope) {
				continue
			}
			if g.Coverage.Whole {
				scopes = []string{domain.ScopeOrganization}
				break
			}
			label := refer(tree, g.Scope, g.project)
			if g.Scope.Type == domain.ScopeUnit && g.Scope.ID == nil {
				if len(g.Coverage.Units) == 0 {
					continue
				}
				ids := domain.Lineage(g.Coverage.Units[0])
				label = domain.Reference{Type: domain.ScopeUnit, Value: tree.SlugPath(ids[len(ids)-1])}.String()
			}
			if !slices.Contains(scopes, label) {
				scopes = append(scopes, label)
			}
		}
		if len(scopes) > 0 {
			result = append(result, models.Access{Permission: permission.Name, Scopes: scopes})
		}
	}
	return result, nil
}
