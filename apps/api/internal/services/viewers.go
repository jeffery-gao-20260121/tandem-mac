package services

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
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
		viewer.Admin && (viewer.Organization == "") != (viewer.Email == ""),
		viewer.Confined && viewer.Organization == "":
		return domain.ErrInvalid
	case viewer.Admin || viewer.Organization == "":
		return nil
	}
	admitted, err := s.store.Admitted(ctx, schemas.AdmittedParams{Organization: viewer.Organization, Email: viewer.Email})
	if err != nil {
		return fmt.Errorf("check the session: %w", err)
	}
	if !admitted {
		return domain.ErrInvalid
	}
	return nil
}

func (s *Services) Me(ctx context.Context, viewer domain.Viewer) (models.Me, error) {
	me := models.Me{Admin: viewer.Admin, Confined: viewer.Confined, Permissions: []models.Access{}}
	if !viewer.Admin {
		me.Email = optional(viewer.Email)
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
	members, err := s.list(ctx, viewer.Organization, schemas.MembersParams{Whole: true, Email: &viewer.Email})
	if err != nil {
		return me, err
	}
	if len(members) > 0 {
		me.Member = &members[0]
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
	organizations, err := s.enterable(ctx, viewer)
	if err != nil {
		return viewer, err
	}
	if !slices.ContainsFunc(organizations, func(item models.Organization) bool { return item.ID == in.Organization }) {
		return viewer, domain.Forbidden("You cannot enter this organization")
	}
	if !viewer.Admin {
		viewer.Organization = in.Organization
		return viewer, nil
	}
	member, err := s.member(ctx, in.Organization, strings.ToLower(strings.TrimSpace(in.Member)))
	if err != nil {
		return viewer, err
	}
	if member.Member.Status != schemas.StatusActive {
		return viewer, domain.Reason{Kind: domain.ErrInactive, Message: "Only active members can be impersonated"}
	}
	previous := viewer
	viewer.Organization, viewer.Email = in.Organization, member.Member.Email
	entries := []audit{{organization: viewer.Organization, actor: viewer, action: started, kind: "member", target: viewer.Email}}
	switch {
	case previous.Impersonating() && previous.Organization == viewer.Organization:
		entries[0].action, entries[0].details = switched, map[string]string{"previous": previous.Email}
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
	viewer.Organization = ""
	if !viewer.Admin {
		return viewer, nil
	}
	viewer.Email = ""
	if !left.Impersonating() {
		return viewer, nil
	}
	return viewer, record(ctx, s.store, stopping(left))
}

func stopping(viewer domain.Viewer) audit {
	return audit{organization: viewer.Organization, actor: viewer, action: stopped, kind: "member", target: viewer.Email}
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
	rows, err := s.store.Admissions(ctx, viewer.Email)
	if err != nil {
		return nil, fmt.Errorf("list the organizations of %s: %w", viewer.Email, err)
	}
	for _, row := range rows {
		if !viewer.Confined || row.ID == viewer.Organization {
			organizations = append(organizations, company(row))
		}
	}
	return organizations, nil
}

func (s *Services) held(ctx context.Context, viewer domain.Viewer) ([]models.Access, error) {
	entitlements, err := s.entitlements(ctx, viewer)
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
			if !slices.Contains(g.Permissions, permission.Name) {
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
