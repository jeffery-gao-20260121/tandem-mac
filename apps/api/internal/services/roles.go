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

func (s *Services) Roles(ctx context.Context, viewer domain.Viewer, in models.RolesInput) (models.Page[models.Role], error) {
	return roleCatalog.browse(ctx, s, browsing{viewer: viewer, input: in, action: "iam.roles.export"}, func() ([]models.Role, error) {
		if err := s.can(ctx, viewer, domain.RolesRead, domain.Target{}); err != nil {
			return nil, err
		}
		return s.roles(ctx, viewer.Organization)
	})
}

func (s *Services) roles(ctx context.Context, organization string) ([]models.Role, error) {
	usage, err := s.store.RoleUsage(ctx, organization)
	if err != nil {
		return nil, fmt.Errorf("count the bindings of the roles: %w", err)
	}
	counts := map[string]int64{}
	for _, row := range usage {
		counts[row.Role] = row.Bindings
	}
	list := []models.Role{}
	for _, role := range domain.Catalog.Roles {
		list = append(list, models.Role{Slug: role.Slug, Permissions: role.Permissions, Predefined: true, Implicit: role.Implicit, Bindings: counts[role.Slug]})
	}
	rows, err := s.store.Roles(ctx, organization)
	if err != nil {
		return nil, fmt.Errorf("list the roles: %w", err)
	}
	for _, row := range rows {
		list = append(list, models.Role{Slug: row.Slug, Name: row.Name, Description: row.Description, Base: row.Base, Permissions: row.Permissions, Bindings: counts[row.Slug]})
	}
	return list, nil
}

func (s *Services) CreateRole(ctx context.Context, viewer domain.Viewer, in models.RoleInput) (models.Role, error) {
	if err := s.can(ctx, viewer, domain.RolesWrite, domain.Target{}); err != nil {
		return models.Role{}, err
	}
	if _, predefined := domain.Catalog.Role(in.Slug); predefined {
		return models.Role{}, domain.Conflict(fmt.Sprintf("%s is a predefined role", in.Slug))
	}
	if _, predefined := domain.Catalog.Role(in.Base); in.Base != "" && !predefined {
		return models.Role{}, domain.Invalid(fmt.Sprintf("The base role %s is not a predefined role", in.Base))
	}
	permissions, err := bindable(in.Permissions)
	if err != nil {
		return models.Role{}, err
	}
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		err := q.CreateRole(ctx, schemas.CreateRoleParams{Organization: viewer.Organization, Slug: in.Slug, Name: strings.TrimSpace(in.Name),
			Description: strings.TrimSpace(in.Description), Base: optional(in.Base), Permissions: permissions})
		if repositories.Duplicate(err) {
			return domain.Conflict(fmt.Sprintf("A role with the slug %s already exists", in.Slug))
		}
		if err != nil {
			return err
		}
		return record(ctx, q, audit{organization: viewer.Organization, actor: viewer, action: "iam.roles.create", kind: "role", target: in.Slug, details: in})
	})
	if err != nil {
		return models.Role{}, fmt.Errorf("create the role %s: %w", in.Slug, err)
	}
	return s.role(ctx, viewer.Organization, in.Slug)
}

func (s *Services) UpdateRole(ctx context.Context, viewer domain.Viewer, in models.RoleUpdate) (models.Role, error) {
	if err := s.can(ctx, viewer, domain.RolesWrite, domain.Target{}); err != nil {
		return models.Role{}, err
	}
	current, err := s.role(ctx, viewer.Organization, in.Role)
	if err != nil {
		return models.Role{}, err
	}
	if current.Predefined {
		return models.Role{}, domain.Conflict("Predefined roles cannot change")
	}
	next := schemas.UpdateRoleParams{Organization: viewer.Organization, Slug: in.Role, Name: current.Name, Description: current.Description, Permissions: current.Permissions}
	if in.Body.Name != nil {
		next.Name = strings.TrimSpace(*in.Body.Name)
	}
	if in.Body.Description != nil {
		next.Description = strings.TrimSpace(*in.Body.Description)
	}
	if in.Body.Permissions != nil {
		if next.Permissions, err = bindable(in.Body.Permissions); err != nil {
			return models.Role{}, err
		}
	}
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		if _, err := q.UpdateRole(ctx, next); err != nil {
			return err
		}
		return record(ctx, q, audit{organization: viewer.Organization, actor: viewer, action: "iam.roles.update", kind: "role", target: in.Role, details: in.Body})
	})
	if err != nil {
		return models.Role{}, fmt.Errorf("update the role %s: %w", in.Role, err)
	}
	return s.role(ctx, viewer.Organization, in.Role)
}

func (s *Services) DeleteRole(ctx context.Context, viewer domain.Viewer, in models.RolePath) error {
	if err := s.can(ctx, viewer, domain.RolesWrite, domain.Target{}); err != nil {
		return err
	}
	current, err := s.role(ctx, viewer.Organization, in.Role)
	if err != nil {
		return err
	}
	switch {
	case current.Predefined:
		return domain.Conflict("Predefined roles cannot be deleted")
	case current.Bindings > 0:
		return domain.Conflict(fmt.Sprintf("The role is used by %d bindings; remove them first", current.Bindings))
	}
	return s.store.Transact(ctx, func(q schemas.Querier) error {
		if _, err := q.DeleteRole(ctx, schemas.DeleteRoleParams{Organization: viewer.Organization, Slug: in.Role}); err != nil {
			return err
		}
		return record(ctx, q, audit{organization: viewer.Organization, actor: viewer, action: "iam.roles.delete", kind: "role", target: in.Role})
	})
}

func (s *Services) role(ctx context.Context, organization, slug string) (models.Role, error) {
	roles, err := s.roles(ctx, organization)
	if err != nil {
		return models.Role{}, err
	}
	index := slices.IndexFunc(roles, func(role models.Role) bool { return role.Slug == slug })
	if index < 0 {
		return models.Role{}, domain.Missing(fmt.Sprintf("Role %s not found", slug))
	}
	return roles[index], nil
}

func bindable(permissions []string) ([]string, error) {
	for _, name := range permissions {
		if permission, found := domain.Catalog.Permission(name); !found || permission.System() {
			return nil, domain.Invalid(fmt.Sprintf("%s is not a permission that roles can hold", name))
		}
	}
	sorted := slices.Clone(permissions)
	slices.Sort(sorted)
	return slices.Compact(sorted), nil
}

var roleCatalog = catalog[models.Role]{
	key: func(r models.Role) string { return r.Slug },
	sorts: map[string]func(models.Role) any{
		"slug":        func(r models.Role) any { return r.Slug },
		"permissions": func(r models.Role) any { return len(r.Permissions) },
		"bindings":    func(r models.Role) any { return r.Bindings },
	},
	filters: map[string]func(models.Role) []string{
		"predefined": func(r models.Role) []string { return one(strconv.FormatBool(r.Predefined)) },
	},
	search: []func(models.Role) string{
		func(r models.Role) string { return r.Slug },
		func(r models.Role) string { return r.Name },
		func(r models.Role) string { return r.Description },
	},
}
