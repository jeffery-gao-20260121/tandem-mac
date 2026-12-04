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

func (s *Services) Groups(ctx context.Context, viewer domain.Viewer, in models.GroupsInput) (models.Page[models.Group], error) {
	return groupCatalog.browse(ctx, s, browsing{viewer: viewer, input: in, action: "iam.groups.export"}, func() ([]models.Group, error) {
		if err := s.can(ctx, viewer, domain.GroupsRead, domain.Target{}); err != nil {
			return nil, err
		}
		return s.allGroups(ctx, viewer.Organization)
	})
}

func (s *Services) allGroups(ctx context.Context, organization string) ([]models.Group, error) {
	rows, err := s.store.Groups(ctx, schemas.GroupsParams{Organization: organization})
	if err != nil {
		return nil, fmt.Errorf("list the groups: %w", err)
	}
	memberships, err := s.store.Memberships(ctx, schemas.MembershipsParams{Organization: organization})
	if err != nil {
		return nil, fmt.Errorf("list the group members: %w", err)
	}
	list := make([]models.Group, 0, len(rows))
	for _, row := range rows {
		item := models.Group{ID: row.ID, Slug: row.Slug, Name: row.Name, Source: row.Source, ExternalID: row.ExternalID, Bindings: row.Bindings, Members: []models.Membership{}}
		for _, m := range memberships {
			if m.Group == row.ID {
				item.Members = append(item.Members, models.Membership{Member: m.Member, Email: m.Email, Name: m.Name, Source: m.Source})
			}
		}
		list = append(list, item)
	}
	return list, nil
}

func (s *Services) CreateGroup(ctx context.Context, viewer domain.Viewer, in models.GroupInput) (models.Group, error) {
	if err := s.can(ctx, viewer, domain.GroupsWrite, domain.Target{}); err != nil {
		return models.Group{}, err
	}
	source := domain.Catalog.Writes(domain.WriterWebsite).Name
	err := s.store.Transact(ctx, func(q schemas.Querier) error {
		id, err := q.CreateGroup(ctx, schemas.CreateGroupParams{Organization: viewer.Organization, Slug: in.Slug, Name: strings.TrimSpace(in.Name), Source: source})
		if repositories.Duplicate(err) {
			return domain.Conflict(fmt.Sprintf("A group with the slug %s already exists", in.Slug))
		}
		if err != nil {
			return err
		}
		return record(ctx, q, audit{organization: viewer.Organization, actor: viewer, action: "iam.groups.create", kind: "group", target: fmt.Sprint(id), details: in})
	})
	if err != nil {
		return models.Group{}, fmt.Errorf("create the group %s: %w", in.Slug, err)
	}
	return s.group(ctx, viewer, in.Slug)
}

func (s *Services) RenameGroup(ctx context.Context, viewer domain.Viewer, in models.GroupUpdate) (models.Group, error) {
	group, err := s.manual(ctx, viewer, in.Group)
	if err != nil {
		return models.Group{}, err
	}
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		if err := q.UpdateGroup(ctx, schemas.UpdateGroupParams{Organization: viewer.Organization, ID: group.ID, Name: strings.TrimSpace(in.Body.Name), ExternalID: group.ExternalID}); err != nil {
			return err
		}
		details := map[string]string{"from": group.Name, "to": in.Body.Name}
		return record(ctx, q, audit{organization: viewer.Organization, actor: viewer, action: "iam.groups.update", kind: "group", target: fmt.Sprint(group.ID), details: details})
	})
	if err != nil {
		return models.Group{}, fmt.Errorf("rename the group %s: %w", in.Group, err)
	}
	return s.group(ctx, viewer, in.Group)
}

func (s *Services) DeleteGroup(ctx context.Context, viewer domain.Viewer, in models.GroupPath) error {
	group, err := s.manual(ctx, viewer, in.Group)
	if err != nil {
		return err
	}
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		return s.drop(ctx, q, viewer, group)
	})
	if err != nil {
		return fmt.Errorf("delete the group %s: %w", in.Group, err)
	}
	return nil
}

func (s *Services) drop(ctx context.Context, q schemas.Querier, actor domain.Actor, group schemas.GroupRow) error {
	organization := tenant(actor)
	bindings, err := q.DeletePrincipalBindings(ctx, schemas.DeletePrincipalBindingsParams{Organization: organization, PrincipalType: domain.PrincipalGroup, PrincipalID: strconv.FormatInt(group.ID, 10)})
	if err != nil {
		return err
	}
	if _, err := q.DeleteGroup(ctx, schemas.DeleteGroupParams{Organization: organization, ID: group.ID}); err != nil {
		return err
	}
	details := map[string]any{"slug": group.Slug, "name": group.Name, "bindings": bindings}
	return record(ctx, q, audit{organization: organization, actor: actor, action: "iam.groups.delete", kind: "group", target: fmt.Sprint(group.ID), details: details})
}

func (s *Services) AddGroupMember(ctx context.Context, viewer domain.Viewer, in models.GroupMemberPath) (models.Group, error) {
	group, member, err := s.enroll(ctx, viewer, in)
	if err != nil {
		return models.Group{}, err
	}
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		added, err := q.AddMembership(ctx, schemas.AddMembershipParams{Organization: viewer.Organization, Group: group.ID, Member: member, Source: domain.Catalog.Writes(domain.WriterWebsite).Name})
		if err != nil || added == 0 {
			return err
		}
		return record(ctx, q, audit{organization: viewer.Organization, actor: viewer, action: "iam.groups.update", kind: "group", target: fmt.Sprint(group.ID), details: map[string]string{"added": member}})
	})
	if err != nil {
		return models.Group{}, fmt.Errorf("add %s to the group %s: %w", member, in.Group, err)
	}
	return s.group(ctx, viewer, in.Group)
}

func (s *Services) RemoveGroupMember(ctx context.Context, viewer domain.Viewer, in models.GroupMemberPath) error {
	group, member, err := s.enroll(ctx, viewer, in)
	if err != nil {
		return err
	}
	return s.store.Transact(ctx, func(q schemas.Querier) error {
		removed, err := q.RemoveMembership(ctx, schemas.RemoveMembershipParams{Organization: viewer.Organization, Group: group.ID, Member: member, Source: domain.Catalog.Writes(domain.WriterWebsite).Name})
		if err != nil {
			return err
		}
		if removed == 0 {
			return domain.Conflict("The member is not a manual member of this group; SCIM maintains synced members")
		}
		return record(ctx, q, audit{organization: viewer.Organization, actor: viewer, action: "iam.groups.update", kind: "group", target: fmt.Sprint(group.ID), details: map[string]string{"removed": member}})
	})
}

func (s *Services) enroll(ctx context.Context, viewer domain.Viewer, in models.GroupMemberPath) (schemas.GroupRow, string, error) {
	if err := s.can(ctx, viewer, domain.GroupsWrite, domain.Target{}); err != nil {
		return schemas.GroupRow{}, "", err
	}
	group, err := s.find(ctx, viewer.Organization, in.Group)
	if err != nil {
		return group, "", err
	}
	member, err := s.member(ctx, viewer.Organization, in.Member)
	if err != nil {
		return group, "", err
	}
	id := strconv.FormatInt(group.ID, 10)
	rows, err := s.store.Bindings(ctx, schemas.BindingsParams{Organization: viewer.Organization, PrincipalType: new(domain.PrincipalGroup), PrincipalID: &id})
	if err != nil {
		return group, "", fmt.Errorf("list the bindings of the group: %w", err)
	}
	roles, err := s.permissions(ctx, viewer.Organization)
	if err != nil {
		return group, "", err
	}
	for _, row := range rows {
		if err := s.permit(ctx, viewer, bound(row), domain.Catalog.Effective(roles[row.Role], row.ScopeType, row.PrincipalType)); err != nil {
			return group, "", err
		}
	}
	return group, member.Member.ID, nil
}

func (s *Services) manual(ctx context.Context, viewer domain.Viewer, slug string) (schemas.GroupRow, error) {
	if err := s.can(ctx, viewer, domain.GroupsWrite, domain.Target{}); err != nil {
		return schemas.GroupRow{}, err
	}
	group, err := s.find(ctx, viewer.Organization, slug)
	if err != nil {
		return group, err
	}
	if source, _ := domain.Catalog.Source(group.Source); len(source.Owns) > 0 {
		return group, domain.Conflict(fmt.Sprintf("The group is maintained by %s", group.Source))
	}
	return group, nil
}

func (s *Services) find(ctx context.Context, organization, slug string) (schemas.GroupRow, error) {
	group, err := s.store.Group(ctx, schemas.GroupParams{Organization: organization, Slug: &slug})
	if repositories.Missing(err) {
		return group, domain.Missing(fmt.Sprintf("Group %s not found", slug))
	}
	if err != nil {
		return group, fmt.Errorf("find the group %s: %w", slug, err)
	}
	return group, nil
}

func (s *Services) group(ctx context.Context, viewer domain.Viewer, slug string) (models.Group, error) {
	groups, err := s.allGroups(ctx, viewer.Organization)
	if err != nil {
		return models.Group{}, err
	}
	for _, group := range groups {
		if group.Slug == slug {
			return group, nil
		}
	}
	return models.Group{}, domain.Missing(fmt.Sprintf("Group %s not found", slug))
}

func (s *Services) GroupMembers(ctx context.Context, viewer domain.Viewer, in models.GroupMembersInput) (models.Page[models.Membership], error) {
	return membershipCatalog.browse(ctx, s, browsing{viewer: viewer, input: in, action: "iam.groups.export"}, func() ([]models.Membership, error) {
		if err := s.can(ctx, viewer, domain.GroupsRead, domain.Target{}); err != nil {
			return nil, err
		}
		group, err := s.group(ctx, viewer, in.Group)
		return group.Members, err
	})
}

var groupCatalog = catalog[models.Group]{
	key: func(g models.Group) string { return g.Slug },
	sorts: map[string]func(models.Group) any{
		"name":     func(g models.Group) any { return g.Name },
		"slug":     func(g models.Group) any { return g.Slug },
		"members":  func(g models.Group) any { return len(g.Members) },
		"bindings": func(g models.Group) any { return g.Bindings },
	},
	filters: map[string]func(models.Group) []string{
		"source": func(g models.Group) []string { return one(g.Source) },
	},
	search: []func(models.Group) string{
		func(g models.Group) string { return g.Name },
		func(g models.Group) string { return g.Slug },
	},
}

var membershipCatalog = catalog[models.Membership]{
	key: func(m models.Membership) string { return m.Member },
	sorts: map[string]func(models.Membership) any{
		"name":  func(m models.Membership) any { return m.Name },
		"email": func(m models.Membership) any { return m.Email },
	},
	filters: map[string]func(models.Membership) []string{
		"source": func(m models.Membership) []string { return one(m.Source) },
	},
	search: []func(models.Membership) string{
		func(m models.Membership) string { return m.Name },
		func(m models.Membership) string { return m.Email },
	},
}
