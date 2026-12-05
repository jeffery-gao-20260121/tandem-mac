package services

import (
	"context"
	"fmt"
	"slices"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

type subject struct {
	ctx          context.Context
	store        Store
	organization string
	id           string
	unit         *string
	reports      []string
	traced       bool
}

type entitlement struct {
	domain.Entitlement
	project string
}

func (x *subject) Member() string {
	return x.id
}

func (x *subject) Unit() (string, error) {
	if x.unit == nil {
		row, err := x.store.Member(x.ctx, schemas.MemberParams{Organization: x.organization, ID: &x.id})
		if err != nil {
			return "", fmt.Errorf("find the unit of %s: %w", x.id, err)
		}
		x.unit = new(plain(row.Path))
	}
	return *x.unit, nil
}

func (x *subject) Reports() ([]string, error) {
	if !x.traced {
		members, err := x.store.Reports(x.ctx, schemas.ReportsParams{Organization: x.organization, Member: x.id})
		if err != nil {
			return nil, fmt.Errorf("trace the reporting line of %s: %w", x.id, err)
		}
		x.reports, x.traced = members, true
	}
	return x.reports, nil
}

func (s *Services) can(ctx context.Context, actor domain.Actor, permission string, target domain.Target) error {
	if declared, _ := domain.Catalog.Permission(permission); declared.System() {
		return system(actor, permission)
	}
	coverage, err := s.coverage(ctx, actor, permission)
	if err != nil {
		return err
	}
	if !coverage.Covers(target) {
		return domain.Denial{Permission: permission}
	}
	return nil
}

func (s *Services) scope(ctx context.Context, actor domain.Actor, permission string) (domain.Coverage, error) {
	coverage, err := s.coverage(ctx, actor, permission)
	if err == nil && coverage.Empty() {
		return coverage, domain.Denial{Permission: permission}
	}
	return coverage, err
}

func (s *Services) coverage(ctx context.Context, actor domain.Actor, permission string) (domain.Coverage, error) {
	entitlements, err := s.entitlements(ctx, actor)
	if err != nil {
		return domain.Coverage{}, err
	}
	return cover(entitlements, permission), nil
}

func cover(entitlements []entitlement, permission string) domain.Coverage {
	var coverage domain.Coverage
	for _, g := range entitlements {
		if slices.Contains(g.Permissions, permission) {
			coverage.Add(g.Coverage)
		}
	}
	return coverage
}

func system(actor domain.Actor, permission string) error {
	switch actor := unwrap(actor).(type) {
	case domain.System:
		return nil
	case domain.Viewer:
		if actor.Admin {
			return nil
		}
	case domain.Key:
		if actor.Level == domain.LevelSystem && actor.Holds(permission) {
			return nil
		}
	}
	return domain.Denial{Permission: permission}
}

func unwrap(actor domain.Actor) domain.Actor {
	if viewer, ok := actor.(domain.Viewer); ok && viewer.Key != nil {
		return *viewer.Key
	}
	return actor
}

func (s *Services) entitlements(ctx context.Context, actor domain.Actor) ([]entitlement, error) {
	switch actor := unwrap(actor).(type) {
	case domain.Viewer:
		if err := admitted(actor); err != nil {
			return nil, err
		}
		entitlements, err := s.entitle(ctx, actor.Organization, actor.Member)
		if err != nil || !actor.Admin {
			return entitlements, err
		}
		impersonation := domain.Entitlement{Permissions: domain.Catalog.Impersonation, Scope: domain.Scope{Type: domain.ScopeOrganization}, Coverage: domain.Coverage{Whole: true}}
		return append(entitlements, entitlement{Entitlement: impersonation}), nil
	case domain.Key:
		switch actor.Level {
		case domain.LevelOrganization:
			whole := domain.Entitlement{Permissions: actor.Permissions, Scope: domain.Scope{Type: domain.ScopeOrganization}, Coverage: domain.Coverage{Whole: true}}
			return []entitlement{{Entitlement: whole}}, nil
		case domain.LevelUser:
			entitlements, err := s.entitle(ctx, actor.Organization, actor.Member)
			for i := range entitlements {
				entitlements[i].Permissions = actor.Narrow(entitlements[i].Permissions)
			}
			return entitlements, err
		}
	}
	return nil, nil
}

func (s *Services) entitle(ctx context.Context, organization, member string) ([]entitlement, error) {
	rows, err := s.store.Entitlements(ctx, schemas.EntitlementsParams{Organization: organization, Member: member})
	if err != nil {
		return nil, fmt.Errorf("list the bindings of %s: %w", member, err)
	}
	who := &subject{ctx: ctx, store: s.store, organization: organization, id: member}
	var entitlements []entitlement
	for _, role := range domain.Catalog.Roles {
		if role.Implicit {
			self := domain.Entitlement{
				Permissions: domain.Catalog.Effective(role.Permissions, domain.ScopeSelf, domain.PrincipalUser),
				Scope:       domain.Scope{Type: domain.ScopeSelf},
				Coverage:    domain.Coverage{Members: []string{member}},
			}
			entitlements = append(entitlements, entitlement{Entitlement: self})
		}
	}
	for _, row := range rows {
		permissions := row.Custom
		if role, predefined := domain.Catalog.Role(row.Role); predefined {
			if role.Implicit {
				continue
			}
			permissions = role.Permissions
		}
		effective := domain.Catalog.Effective(permissions, row.ScopeType, row.PrincipalType)
		scope, known := domain.Catalog.Scope(row.ScopeType)
		if len(effective) == 0 || !known {
			continue
		}
		object := domain.Object{Path: plain(row.Path)}
		if row.ScopeID != nil {
			object.ID = *row.ScopeID
		}
		coverage, err := scope.Resolve(who, object)
		if err != nil {
			return nil, err
		}
		g := domain.Entitlement{Permissions: effective, Scope: domain.Scope{Type: row.ScopeType, ID: row.ScopeID}, Coverage: coverage}
		entitlements = append(entitlements, entitlement{Entitlement: g, project: plain(row.Project)})
	}
	return entitlements, nil
}

func (s *Services) tree(ctx context.Context, organization string) (domain.Tree, error) {
	rows, err := s.store.Units(ctx, organization)
	if err != nil {
		return domain.Tree{}, fmt.Errorf("list the units: %w", err)
	}
	units := make([]domain.Unit, 0, len(rows))
	for _, row := range rows {
		units = append(units, domain.Unit{ID: row.ID, Parent: row.Parent, Slug: row.Slug, Name: row.Name, Kind: row.Kind, Path: row.Path})
	}
	return domain.NewTree(units), nil
}

func (s *Services) member(ctx context.Context, organization, id string) (schemas.MemberRow, error) {
	row, err := s.store.Member(ctx, schemas.MemberParams{Organization: organization, ID: &id})
	if repositories.Missing(err) {
		return row, domain.Missing("The member is not in this organization")
	}
	if err != nil {
		return row, fmt.Errorf("find the member %s: %w", id, err)
	}
	return row, nil
}

func (s *Services) project(ctx context.Context, organization, slug string) (schemas.ProjectRow, error) {
	row, err := s.store.Project(ctx, schemas.ProjectParams{Organization: organization, Slug: slug})
	if repositories.Missing(err) {
		return row, domain.Missing("Project not found")
	}
	if err != nil {
		return row, fmt.Errorf("find the project %s: %w", slug, err)
	}
	return row, nil
}

func memberTarget(row schemas.MemberRow) domain.Target {
	return domain.MemberTarget(row.Member.ID, row.Path)
}

func projectTarget(row schemas.ProjectRow) domain.Target {
	return domain.ProjectTarget(row.Project.ID, row.Path)
}

func tenant(actor domain.Actor) string {
	switch actor := actor.(type) {
	case domain.Viewer:
		return actor.Organization
	case domain.Key:
		return actor.Organization
	}
	return ""
}

type located struct {
	scope  domain.Scope
	target domain.Target
	label  string
}

func (s *Services) locate(ctx context.Context, organization string, tree domain.Tree, reference domain.Reference) (located, error) {
	place := located{scope: domain.Scope{Type: reference.Type}, label: reference.String()}
	switch {
	case reference.Value == "":
		return place, nil
	case reference.Type == domain.ScopeUnit:
		unit, found := tree.Find(reference.Value)
		if !found {
			return place, domain.Missing(fmt.Sprintf("Unit %s not found", reference.Value))
		}
		place.scope.ID, place.target = &unit.ID, domain.UnitTarget(&unit.Path)
	case reference.Type == domain.ScopeProject:
		project, err := s.project(ctx, organization, reference.Value)
		if err != nil {
			return place, err
		}
		place.scope.ID, place.target = &project.Project.ID, projectTarget(project)
	}
	return place, nil
}

func refer(tree domain.Tree, scope domain.Scope, project string) string {
	switch {
	case scope.ID == nil:
		return scope.Type
	case scope.Type == domain.ScopeUnit:
		return domain.Reference{Type: scope.Type, Value: tree.SlugPath(*scope.ID)}.String()
	}
	return domain.Reference{Type: scope.Type, Value: project}.String()
}

func admitted(viewer domain.Viewer) error {
	if viewer.Organization == "" {
		return domain.Forbidden("Select an organization first")
	}
	return nil
}
