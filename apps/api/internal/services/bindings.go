package services

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

const (
	relationOwn        = "own"
	relationInherited  = "inherited"
	relationDescendant = "descendant"
)

var scopes = []string{domain.ScopeOrganization, domain.ScopeUnit, domain.ScopeProject, domain.ScopeSelf, domain.ScopeReports}

func (s *Services) permissions(ctx context.Context, organization string) (map[string][]string, error) {
	roles := map[string][]string{}
	for _, role := range domain.Catalog.Roles {
		if !role.Implicit {
			roles[role.Slug] = role.Permissions
		}
	}
	rows, err := s.store.Roles(ctx, organization)
	if err != nil {
		return nil, fmt.Errorf("list the roles: %w", err)
	}
	for _, row := range rows {
		roles[row.Slug] = row.Permissions
	}
	return roles, nil
}

func (s *Services) permit(ctx context.Context, actor domain.Actor, target domain.Target, permissions []string) error {
	writers, err := s.coverage(ctx, actor, domain.BindingsWrite)
	if err != nil {
		return err
	}
	if !writers.Covers(target) {
		return domain.Denial{Permission: domain.BindingsWrite}
	}
	if writers.Whole {
		return nil
	}
	for _, permission := range permissions {
		if err := s.can(ctx, actor, permission, target); err != nil {
			return err
		}
	}
	return nil
}

func bound(row schemas.BindingsRow) domain.Target {
	scope := domain.Scope{Type: row.ScopeType, ID: row.ScopeID}
	switch {
	case scope.Relative() || row.ScopeID == nil:
		return domain.Target{}
	case row.ScopeType == domain.ScopeProject:
		return domain.ProjectTarget(*row.ScopeID, row.Owner)
	}
	return domain.UnitTarget(row.Path)
}

func (s *Services) Bindings(ctx context.Context, viewer domain.Viewer, in models.BindingsInput) (models.Page[models.Binding], error) {
	return bindingCatalog.browse(ctx, s, browsing{viewer: viewer, input: in, action: "iam.bindings.export"}, func() ([]models.Binding, error) {
		coverage, err := s.scope(ctx, viewer, domain.BindingsRead)
		if err != nil {
			return nil, err
		}
		var at *place
		if in.Node != "" {
			found, err := s.node(ctx, viewer.Organization, in.Node)
			if err != nil {
				return nil, err
			}
			at = &found
		}
		rows, err := s.store.Bindings(ctx, schemas.BindingsParams{Organization: viewer.Organization})
		if err != nil {
			return nil, fmt.Errorf("list the bindings: %w", err)
		}
		roles, err := s.permissions(ctx, viewer.Organization)
		if err != nil {
			return nil, err
		}
		tree, err := s.tree(ctx, viewer.Organization)
		if err != nil {
			return nil, err
		}
		list := []models.Binding{}
		for _, row := range rows {
			if !coverage.Covers(bound(row)) {
				continue
			}
			item := binding(row, tree, roles)
			if at != nil {
				relation, related := relate(*at, row)
				if !related {
					continue
				}
				item.Relation = &relation
			}
			list = append(list, item)
		}
		return list, nil
	})
}

func relate(at place, row schemas.BindingsRow) (string, bool) {
	relative := domain.Scope{Type: row.ScopeType, ID: row.ScopeID}.Relative()
	organizational := row.ScopeType == domain.ScopeOrganization || relative
	node := at.scope
	switch node.Type {
	case domain.ScopeOrganization:
		if organizational {
			return relationOwn, true
		}
		return relationDescendant, true
	case domain.ScopeUnit:
		path := at.target.Units[0]
		switch {
		case organizational:
			return relationInherited, true
		case row.ScopeType == domain.ScopeUnit && *row.ScopeID == *node.ID:
			return relationOwn, true
		case row.ScopeType == domain.ScopeUnit && domain.Within(path, plain(row.Path)):
			return relationInherited, true
		case row.ScopeType == domain.ScopeUnit && domain.Within(plain(row.Path), path), row.ScopeType == domain.ScopeProject && domain.Within(plain(row.Owner), path):
			return relationDescendant, true
		}
	case domain.ScopeProject:
		switch {
		case organizational:
			return relationInherited, true
		case row.ScopeType == domain.ScopeProject && *row.ScopeID == *node.ID:
			return relationOwn, true
		case row.ScopeType == domain.ScopeUnit && len(at.target.Units) > 0 && domain.Within(at.target.Units[0], plain(row.Path)):
			return relationInherited, true
		}
	}
	return "", false
}

func binding(row schemas.BindingsRow, tree domain.Tree, roles map[string][]string) models.Binding {
	item := models.Binding{
		ID:          row.ID,
		Principal:   row.PrincipalType + ":" + row.PrincipalID,
		Name:        row.Name,
		Role:        row.Role,
		Scope:       refer(tree, domain.Scope{Type: row.ScopeType, ID: row.ScopeID}, plain(row.Project)),
		Permissions: domain.Catalog.Effective(roles[row.Role], row.ScopeType, row.PrincipalType),
	}
	if row.PrincipalType == domain.PrincipalGroup {
		item.Principal, item.Size = row.PrincipalType+":"+plain(row.Group), &row.Size
	}
	return item
}

func (s *Services) principal(ctx context.Context, organization, text string) (string, string, error) {
	kind, value, _ := strings.Cut(text, ":")
	switch kind {
	case domain.PrincipalUser:
		member, err := s.member(ctx, organization, strings.ToLower(value))
		return kind, member.Member.Email, err
	case domain.PrincipalGroup:
		group, err := s.store.Group(ctx, schemas.GroupParams{Organization: organization, Slug: &value})
		if repositories.Missing(err) {
			return "", "", domain.Missing(fmt.Sprintf("Group %s not found", value))
		}
		if err != nil {
			return "", "", fmt.Errorf("find the group %s: %w", value, err)
		}
		return kind, strconv.FormatInt(group.ID, 10), nil
	}
	return "", "", domain.Invalid("The principal must be user:<email> or group:<slug>")
}

func (s *Services) CreateBinding(ctx context.Context, viewer domain.Viewer, in models.BindingInput) (models.Binding, error) {
	if err := admitted(viewer); err != nil {
		return models.Binding{}, err
	}
	kind, id, err := s.principal(ctx, viewer.Organization, in.Principal)
	if err != nil {
		return models.Binding{}, err
	}
	roles, err := s.permissions(ctx, viewer.Organization)
	if err != nil {
		return models.Binding{}, err
	}
	permissions, known := roles[in.Role]
	if !known {
		return models.Binding{}, domain.Invalid(fmt.Sprintf("Role %s does not exist or cannot be bound", in.Role))
	}
	reference, err := domain.ParseReference(in.Scope, scopes...)
	if err != nil {
		return models.Binding{}, err
	}
	tree, err := s.tree(ctx, viewer.Organization)
	if err != nil {
		return models.Binding{}, err
	}
	at, err := s.locate(ctx, viewer.Organization, tree, reference)
	if err != nil {
		return models.Binding{}, err
	}
	effective := domain.Catalog.Effective(permissions, at.scope.Type, kind)
	if len(effective) == 0 {
		return models.Binding{}, domain.Invalid(fmt.Sprintf("No permission of %s can be bound on %s to a %s", in.Role, at.scope.Type, kind))
	}
	if at.scope.Relative() {
		at.target = domain.Target{}
	}
	if err := s.permit(ctx, viewer, at.target, effective); err != nil {
		return models.Binding{}, err
	}
	var created int64
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		created, err = q.CreateBinding(ctx, schemas.CreateBindingParams{
			Organization: viewer.Organization, PrincipalType: kind, PrincipalID: id, Role: in.Role, ScopeType: at.scope.Type, ScopeID: at.scope.ID,
		})
		if repositories.Missing(err) {
			return domain.Conflict("The principal already has this role on this scope")
		}
		if err != nil {
			return err
		}
		details := map[string]any{"principal": in.Principal, "role": in.Role, "scope": at.label, "permissions": effective}
		return record(ctx, q, audit{organization: viewer.Organization, actor: viewer, action: "iam.bindings.create", kind: "binding", target: fmt.Sprint(created), details: details})
	})
	if err != nil {
		return models.Binding{}, fmt.Errorf("create the binding: %w", err)
	}
	rows, err := s.store.Bindings(ctx, schemas.BindingsParams{Organization: viewer.Organization, ID: &created})
	if err != nil || len(rows) == 0 {
		return models.Binding{}, err
	}
	return binding(rows[0], tree, roles), nil
}

func (s *Services) DeleteBinding(ctx context.Context, viewer domain.Viewer, in models.BindingPath) error {
	if err := admitted(viewer); err != nil {
		return err
	}
	rows, err := s.store.Bindings(ctx, schemas.BindingsParams{Organization: viewer.Organization, ID: &in.ID})
	if err != nil {
		return fmt.Errorf("find the binding: %w", err)
	}
	if len(rows) == 0 {
		return domain.Missing("Binding not found")
	}
	row := rows[0]
	roles, err := s.permissions(ctx, viewer.Organization)
	if err != nil {
		return err
	}
	if err := s.permit(ctx, viewer, bound(row), domain.Catalog.Effective(roles[row.Role], row.ScopeType, row.PrincipalType)); err != nil {
		return err
	}
	tree, err := s.tree(ctx, viewer.Organization)
	if err != nil {
		return err
	}
	item := binding(row, tree, roles)
	return s.store.Transact(ctx, func(q schemas.Querier) error {
		if _, err := q.DeleteBinding(ctx, schemas.DeleteBindingParams{Organization: viewer.Organization, ID: in.ID}); err != nil {
			return err
		}
		details := map[string]any{"principal": item.Principal, "role": item.Role, "scope": item.Scope}
		return record(ctx, q, audit{organization: viewer.Organization, actor: viewer, action: "iam.bindings.delete", kind: "binding", target: fmt.Sprint(in.ID), details: details})
	})
}

func (s *Services) Principals(ctx context.Context, viewer domain.Viewer, in models.PrincipalsInput) (models.Page[models.Principal], error) {
	return principalCatalog.browse(ctx, s, browsing{viewer: viewer, input: in, action: "iam.bindings.export"}, func() ([]models.Principal, error) {
		if _, err := s.scope(ctx, viewer, domain.BindingsWrite); err != nil {
			return nil, err
		}
		members, err := s.store.Members(ctx, schemas.MembersParams{Organization: viewer.Organization, Whole: true, Paths: []string{}, Emails: []string{}, Status: new(schemas.StatusActive)})
		if err != nil {
			return nil, fmt.Errorf("search the members: %w", err)
		}
		tree, err := s.tree(ctx, viewer.Organization)
		if err != nil {
			return nil, err
		}
		list := []models.Principal{}
		for _, row := range members {
			list = append(list, models.Principal{Principal: domain.PrincipalUser + ":" + row.Member.Email, Name: row.Member.Name, Unit: slugs(tree, row.Member.Unit)})
		}
		groups, err := s.store.Groups(ctx, schemas.GroupsParams{Organization: viewer.Organization})
		if err != nil {
			return nil, fmt.Errorf("search the groups: %w", err)
		}
		sizes, err := s.sizes(ctx, viewer.Organization)
		if err != nil {
			return nil, err
		}
		for _, row := range groups {
			list = append(list, models.Principal{Principal: domain.PrincipalGroup + ":" + row.Slug, Name: row.Name, Size: new(sizes[row.ID])})
		}
		return list, nil
	})
}

func (s *Services) sizes(ctx context.Context, organization string) (map[int64]int64, error) {
	rows, err := s.store.Memberships(ctx, schemas.MembershipsParams{Organization: organization})
	if err != nil {
		return nil, fmt.Errorf("list the group members: %w", err)
	}
	sizes := map[int64]int64{}
	for _, row := range rows {
		sizes[row.Group]++
	}
	return sizes, nil
}

var bindingCatalog = catalog[models.Binding]{
	key: func(b models.Binding) string { return fmt.Sprintf("%020d", b.ID) },
	sorts: map[string]func(models.Binding) any{
		"principal": func(b models.Binding) any { return b.Principal },
		"name":      func(b models.Binding) any { return b.Name },
		"role":      func(b models.Binding) any { return b.Role },
		"scope":     func(b models.Binding) any { return b.Scope },
	},
	filters: map[string]func(models.Binding) []string{
		"principal":      func(b models.Binding) []string { return one(b.Principal) },
		"role":           func(b models.Binding) []string { return one(b.Role) },
		"scope":          func(b models.Binding) []string { return one(b.Scope) },
		"scope_type":     func(b models.Binding) []string { kind, _, _ := strings.Cut(b.Scope, ":"); return one(kind) },
		"principal_type": func(b models.Binding) []string { kind, _, _ := strings.Cut(b.Principal, ":"); return one(kind) },
		"relation":       func(b models.Binding) []string { return present(b.Relation) },
	},
	search: []func(models.Binding) string{
		func(b models.Binding) string { return b.Principal },
		func(b models.Binding) string { return b.Name },
		func(b models.Binding) string { return b.Scope },
	},
}

var principalCatalog = catalog[models.Principal]{
	key: func(p models.Principal) string { return p.Principal },
	sorts: map[string]func(models.Principal) any{
		"name":      func(p models.Principal) any { return p.Name },
		"principal": func(p models.Principal) any { return p.Principal },
	},
	filters: map[string]func(models.Principal) []string{
		"type": func(p models.Principal) []string { kind, _, _ := strings.Cut(p.Principal, ":"); return one(kind) },
	},
	search: []func(models.Principal) string{
		func(p models.Principal) string { return p.Name },
		func(p models.Principal) string { return p.Principal },
	},
}
