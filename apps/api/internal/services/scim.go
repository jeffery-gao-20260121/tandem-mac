package services

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

func (s *Services) scim(ctx context.Context, key domain.Key) (string, error) {
	if key.Level != domain.LevelOrganization {
		return "", domain.Denial{Permission: domain.Scim}
	}
	return domain.Catalog.Writes(domain.WriterProvider).Name, s.can(ctx, key, domain.Scim, domain.Target{})
}

func (s *Services) SyncedMembers(ctx context.Context, key domain.Key, in models.ScimQuery) ([]models.Member, int64, error) {
	source, err := s.scim(ctx, key)
	if err != nil {
		return nil, 0, err
	}
	rows, err := s.store.Members(ctx, schemas.MembersParams{Organization: key.Organization, Whole: true, Paths: []string{}, Members: []string{}, Source: &source,
		Email: in.Name, ExternalID: in.External, Size: new(int64(in.Count)), Skip: int64(in.Start - 1)})
	if err != nil {
		return nil, 0, fmt.Errorf("list the synced members: %w", err)
	}
	tree, err := s.tree(ctx, key.Organization)
	if err != nil {
		return nil, 0, err
	}
	list := make([]models.Member, 0, len(rows))
	var total int64
	for _, row := range rows {
		total = row.Total
		list = append(list, memberModel(row.Member, row.ManagerName, row.Groups, row.Bindings, tree))
	}
	if len(rows) == 0 && (in.Start > 1 || in.Count == 0) {
		_, total, err = s.SyncedMembers(ctx, key, models.ScimQuery{Name: in.Name, External: in.External, Start: 1, Count: 1})
	}
	return list, total, err
}

func (s *Services) SyncedMember(ctx context.Context, key domain.Key, id string) (models.Member, error) {
	source, err := s.scim(ctx, key)
	if err != nil {
		return models.Member{}, err
	}
	if !domain.ValidID(id) {
		return models.Member{}, domain.Missing(fmt.Sprintf("User %s not found", id))
	}
	members, err := s.list(ctx, key.Organization, schemas.MembersParams{Whole: true, ID: &id, Source: &source})
	if err != nil {
		return models.Member{}, err
	}
	if len(members) == 0 {
		return models.Member{}, domain.Missing(fmt.Sprintf("User %s not found", id))
	}
	return members[0], nil
}

func (s *Services) SyncMember(ctx context.Context, key domain.Key, user models.ScimUser) (models.Member, error) {
	source, err := s.scim(ctx, key)
	if err != nil {
		return models.Member{}, err
	}
	email := strings.ToLower(strings.TrimSpace(user.Email))
	if email != "" && !domain.ValidEmail(email) || email == "" && user.ID == "" {
		return models.Member{}, domain.Invalid(fmt.Sprintf("userName %q is not an email address", user.Email))
	}
	id := user.ID
	e := &effects{}
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		e.q = q
		var previous *schemas.Member
		entry := schemas.SaveMemberParams{Organization: key.Organization, Email: email, Account: schemas.AccountNone, Status: schemas.StatusActive, Attributes: pack(map[string]string{})}
		lookup := schemas.MemberParams{Organization: key.Organization, Email: &email}
		if id != "" {
			if !domain.ValidID(id) {
				return domain.Missing(fmt.Sprintf("User %s not found", id))
			}
			lookup = schemas.MemberParams{Organization: key.Organization, ID: &id}
		}
		current, err := q.Member(ctx, lookup)
		switch {
		case repositories.Missing(err) && id != "", err == nil && id != "" && current.Member.Source != source:
			return domain.Missing(fmt.Sprintf("User %s not found", id))
		case repositories.Missing(err):
			entry.Name = email[:strings.Index(email, "@")]
			if entry.Timezone, err = s.timezone(ctx, q, key.Organization); err != nil {
				return err
			}
		case err != nil:
			return err
		case id == "" && current.Member.Source == source:
			return domain.Conflict(fmt.Sprintf("%s is already a synced member", email))
		default:
			previous = &current.Member
			entry = schemas.SaveMemberParams(current.Member)
		}
		if email != "" && email != entry.Email {
			if _, err := q.Member(ctx, schemas.MemberParams{Organization: key.Organization, Email: &email}); err == nil {
				return domain.Conflict(fmt.Sprintf("%s belongs to another member", email))
			} else if !repositories.Missing(err) {
				return err
			}
			entry.Email = email
		}
		entry.Source = source
		details := map[string]any{}
		if err := s.adopt(ctx, q, &entry, user, details); err != nil {
			return err
		}
		id, err = s.save(ctx, q, e, change{actor: key, entry: entry, previous: previous, extra: details})
		return err
	})
	if err != nil {
		return models.Member{}, err
	}
	s.evict(e)
	return s.SyncedMember(ctx, key, id)
}

func (s *Services) adopt(ctx context.Context, q schemas.Querier, entry *schemas.SaveMemberParams, user models.ScimUser, details map[string]any) error {
	if user.Name != nil && strings.TrimSpace(*user.Name) != "" {
		entry.Name = strings.TrimSpace(*user.Name)
	}
	if user.ExternalID.Sent {
		entry.ExternalID = user.ExternalID.Pointer()
	}
	if user.Active != nil {
		entry.Status = schemas.StatusInactive
		if *user.Active {
			entry.Status = schemas.StatusActive
		}
	}
	if user.Timezone != nil && domain.ValidTimezone(*user.Timezone) {
		entry.Timezone = *user.Timezone
	}
	if user.Manager.Sent {
		entry.Manager = user.Manager.Pointer()
		if entry.Manager != nil && (!domain.ValidID(*entry.Manager) || *entry.Manager == entry.ID) {
			entry.Manager = nil
		}
		if entry.Manager != nil {
			if _, err := q.Member(ctx, schemas.MemberParams{Organization: entry.Organization, ID: entry.Manager}); repositories.Missing(err) {
				entry.Manager = nil
			} else if err != nil {
				return err
			}
		}
	}
	if user.Department != nil && strings.TrimSpace(*user.Department) != "" {
		unit, found, err := s.department(ctx, entry.Organization, strings.TrimSpace(*user.Department))
		if err != nil {
			return err
		}
		if found {
			entry.Unit = &unit
		} else {
			details["department"] = *user.Department
		}
	}
	if len(user.Attributes) > 0 {
		attributes := map[string]string{}
		_ = json.Unmarshal(entry.Attributes, &attributes)
		for name, value := range user.Attributes {
			if value == nil {
				delete(attributes, name)
			} else {
				attributes[name] = *value
			}
		}
		if err := domain.CheckAttributes(attributes); err != nil {
			return err
		}
		entry.Attributes = pack(attributes)
	}
	return nil
}

func (s *Services) department(ctx context.Context, organization, department string) (int64, bool, error) {
	tree, err := s.tree(ctx, organization)
	if err != nil {
		return 0, false, err
	}
	if unit, found := tree.Find(department); found {
		return unit.ID, true, nil
	}
	var matches []domain.Unit
	for _, unit := range tree.Units() {
		if strings.EqualFold(strings.TrimSpace(unit.Name), department) {
			matches = append(matches, unit)
		}
	}
	if len(matches) == 1 {
		return matches[0].ID, true, nil
	}
	return 0, false, nil
}

func (s *Services) UnsyncMember(ctx context.Context, key domain.Key, id string) error {
	source, err := s.scim(ctx, key)
	if err != nil {
		return err
	}
	if !domain.ValidID(id) {
		return domain.Missing(fmt.Sprintf("User %s not found", id))
	}
	e := &effects{}
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		e.q = q
		current, err := q.Member(ctx, schemas.MemberParams{Organization: key.Organization, ID: &id})
		if repositories.Missing(err) || err == nil && current.Member.Source != source {
			return domain.Missing(fmt.Sprintf("User %s not found", id))
		}
		if err != nil {
			return err
		}
		entry := schemas.SaveMemberParams(current.Member)
		entry.Status, entry.Source = schemas.StatusInactive, domain.Catalog.Writes(domain.WriterWebsite).Name
		_, err = s.save(ctx, q, e, change{actor: key, entry: entry, previous: &current.Member})
		return err
	})
	if err != nil {
		return err
	}
	s.evict(e)
	return nil
}

func (s *Services) SyncedGroups(ctx context.Context, key domain.Key, in models.ScimQuery) ([]models.Group, int64, error) {
	source, err := s.scim(ctx, key)
	if err != nil {
		return nil, 0, err
	}
	rows, err := s.store.Groups(ctx, schemas.GroupsParams{Organization: key.Organization, Source: &source, Name: in.Name, ExternalID: in.External,
		Size: new(int64(in.Count)), Skip: int64(in.Start - 1)})
	if err != nil {
		return nil, 0, fmt.Errorf("list the synced groups: %w", err)
	}
	memberships, err := s.store.Memberships(ctx, schemas.MembershipsParams{Organization: key.Organization, Source: &source})
	if err != nil {
		return nil, 0, fmt.Errorf("list the synced group members: %w", err)
	}
	list := make([]models.Group, 0, len(rows))
	var total int64
	for _, row := range rows {
		total = row.Total
		item := models.Group{ID: row.ID, Slug: row.Slug, Name: row.Name, Source: row.Source, ExternalID: row.ExternalID, Bindings: row.Bindings, Members: []models.Membership{}}
		for _, m := range memberships {
			if m.Group == row.ID {
				item.Members = append(item.Members, models.Membership{Member: m.Member, Email: m.Email, Name: m.Name, Source: m.Source})
			}
		}
		list = append(list, item)
	}
	if len(rows) == 0 && (in.Start > 1 || in.Count == 0) {
		_, total, err = s.SyncedGroups(ctx, key, models.ScimQuery{Name: in.Name, External: in.External, Start: 1, Count: 1})
	}
	return list, total, err
}

func (s *Services) SyncedGroup(ctx context.Context, key domain.Key, id string) (models.Group, error) {
	source, err := s.scim(ctx, key)
	if err != nil {
		return models.Group{}, err
	}
	group, err := s.synced(ctx, s.store, key.Organization, source, id)
	if err != nil {
		return models.Group{}, err
	}
	groups, err := s.allGroups(ctx, key.Organization)
	if err != nil {
		return models.Group{}, err
	}
	for _, item := range groups {
		if item.ID == group.ID {
			item.Members = slices.DeleteFunc(item.Members, func(m models.Membership) bool { return m.Source != source })
			return item, nil
		}
	}
	return models.Group{}, domain.Missing("Group not found")
}

func (s *Services) synced(ctx context.Context, q schemas.Querier, organization, source, id string) (schemas.GroupRow, error) {
	number, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return schemas.GroupRow{}, domain.Missing("Group not found")
	}
	group, err := q.Group(ctx, schemas.GroupParams{Organization: organization, ID: &number})
	if repositories.Missing(err) || err == nil && group.Source != source {
		return group, domain.Missing("Group not found")
	}
	return group, err
}

func (s *Services) SyncGroup(ctx context.Context, key domain.Key, id string, in models.ScimGroup) (models.Group, error) {
	source, err := s.scim(ctx, key)
	if err != nil {
		return models.Group{}, err
	}
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		var group schemas.GroupRow
		details := map[string]any{}
		action := "iam.groups.update"
		if id == "" {
			if in.Name == nil || strings.TrimSpace(*in.Name) == "" {
				return domain.Invalid("displayName is required")
			}
			if err := s.unique(ctx, q, key.Organization, source, *in.Name, 0); err != nil {
				return err
			}
			slug, err := s.slug(ctx, q, key.Organization, *in.Name)
			if err != nil {
				return err
			}
			created, err := q.CreateGroup(ctx, schemas.CreateGroupParams{Organization: key.Organization, Slug: slug, Name: strings.TrimSpace(*in.Name), Source: source,
				ExternalID: in.ExternalID.Pointer()})
			if err != nil {
				return err
			}
			group = schemas.GroupRow{ID: created, Slug: slug, Name: strings.TrimSpace(*in.Name), Source: source, ExternalID: in.ExternalID.Pointer()}
			id, action, details["slug"] = strconv.FormatInt(created, 10), "iam.groups.create", slug
		} else {
			if group, err = s.synced(ctx, q, key.Organization, source, id); err != nil {
				return err
			}
			next := schemas.UpdateGroupParams{Organization: key.Organization, ID: group.ID, Name: group.Name, ExternalID: group.ExternalID}
			if in.Name != nil && strings.TrimSpace(*in.Name) != group.Name {
				if err := s.unique(ctx, q, key.Organization, source, *in.Name, group.ID); err != nil {
					return err
				}
				next.Name, details["name"] = strings.TrimSpace(*in.Name), strings.TrimSpace(*in.Name)
			}
			if in.ExternalID.Sent {
				next.ExternalID, details["external_id"] = in.ExternalID.Pointer(), in.ExternalID.Pointer()
			}
			if err := q.UpdateGroup(ctx, next); err != nil {
				return err
			}
		}
		if err := s.regroup(ctx, q, key.Organization, group, in, details); err != nil {
			return err
		}
		if len(details) == 0 && action == "iam.groups.update" {
			return nil
		}
		return record(ctx, q, audit{organization: key.Organization, actor: key, action: action, kind: "group", target: id, details: details})
	})
	if err != nil {
		return models.Group{}, err
	}
	return s.SyncedGroup(ctx, key, id)
}

func (s *Services) regroup(ctx context.Context, q schemas.Querier, organization string, group schemas.GroupRow, in models.ScimGroup, details map[string]any) error {
	source, id := group.Source, group.ID
	add, remove := in.Add, in.Remove
	if in.Members != nil {
		members := slices.DeleteFunc(slices.Clone(*in.Members), func(member string) bool { return !domain.ValidID(member) })
		removed, err := q.PruneMemberships(ctx, schemas.PruneMembershipsParams{Organization: organization, ID: id, Source: source, Members: members})
		if err != nil {
			return err
		}
		if removed > 0 {
			details["removed"] = removed
		}
		add = append(add, *in.Members...)
	}
	for _, member := range add {
		if !domain.ValidID(member) {
			return domain.Invalid(fmt.Sprintf("%s is not a member of this organization", member))
		}
		if _, err := q.Member(ctx, schemas.MemberParams{Organization: organization, ID: &member}); repositories.Missing(err) {
			return domain.Invalid(fmt.Sprintf("%s is not a member of this organization", member))
		} else if err != nil {
			return err
		}
		added, err := q.AddMembership(ctx, schemas.AddMembershipParams{Organization: organization, Group: id, Member: member, Source: source})
		if err != nil {
			return err
		}
		if added > 0 {
			details["added"] = append(asStrings(details["added"]), member)
		}
	}
	for _, member := range remove {
		if !domain.ValidID(member) {
			continue
		}
		removed, err := q.RemoveMembership(ctx, schemas.RemoveMembershipParams{Organization: organization, Group: id, Member: member, Source: source})
		if err != nil {
			return err
		}
		if removed > 0 {
			details["removed"] = append(asStrings(details["removed"]), member)
		}
	}
	return nil
}

func asStrings(value any) []string {
	list, _ := value.([]string)
	return list
}

func (s *Services) unique(ctx context.Context, q schemas.Querier, organization, source, name string, except int64) error {
	rows, err := q.Groups(ctx, schemas.GroupsParams{Organization: organization, Source: &source, Name: new(strings.TrimSpace(name))})
	if err != nil {
		return err
	}
	for _, row := range rows {
		if row.ID != except {
			return domain.Conflict(fmt.Sprintf("A synced group named %s already exists", name))
		}
	}
	return nil
}

func (s *Services) slug(ctx context.Context, q schemas.Querier, organization, name string) (string, error) {
	base := domain.Slugify(name)
	if base == "" {
		base = domain.PrincipalGroup
	}
	taken, err := q.Slugs(ctx, schemas.SlugsParams{Organization: organization, Base: base})
	if err != nil {
		return "", err
	}
	slug := base
	for n := 2; slices.Contains(taken, slug); n++ {
		suffix := "-" + strconv.Itoa(n)
		slug = strings.TrimRight(base[:min(len(base), 64-len(suffix))], "-") + suffix
	}
	return slug, nil
}

func (s *Services) UnsyncGroup(ctx context.Context, key domain.Key, id string) error {
	source, err := s.scim(ctx, key)
	if err != nil {
		return err
	}
	return s.store.Transact(ctx, func(q schemas.Querier) error {
		group, err := s.synced(ctx, q, key.Organization, source, id)
		if err != nil {
			return err
		}
		return s.drop(ctx, q, key, group)
	})
}

func (s *Services) Sync(ctx context.Context, viewer domain.Viewer) (models.Sync, error) {
	if err := s.can(ctx, viewer, domain.KeysWrite, domain.Target{}); err != nil {
		return models.Sync{}, err
	}
	source := domain.Catalog.Writes(domain.WriterProvider).Name
	keys, err := s.keys(ctx, schemas.KeysParams{Levels: []string{string(domain.LevelOrganization)}, Organization: &viewer.Organization, Permission: new(domain.Scim)})
	if err != nil {
		return models.Sync{}, err
	}
	members, err := s.store.Members(ctx, schemas.MembersParams{Organization: viewer.Organization, Whole: true, Paths: []string{}, Members: []string{}, Source: &source, Size: new(int64(1))})
	if err != nil {
		return models.Sync{}, fmt.Errorf("count the synced members: %w", err)
	}
	groups, err := s.store.Groups(ctx, schemas.GroupsParams{Organization: viewer.Organization, Source: &source, Size: new(int64(1))})
	if err != nil {
		return models.Sync{}, fmt.Errorf("count the synced groups: %w", err)
	}
	result := models.Sync{URL: s.origin + "/scim/v2", Keys: keys}
	if len(members) > 0 {
		result.Members = members[0].Total
	}
	if len(groups) > 0 {
		result.Groups = groups[0].Total
	}
	return result, nil
}

func (s *Services) StopSync(ctx context.Context, viewer domain.Viewer) error {
	if err := s.can(ctx, viewer, domain.KeysWrite, domain.Target{}); err != nil {
		return err
	}
	synced := domain.Catalog.Writes(domain.WriterProvider).Name
	manual := domain.Catalog.Writes(domain.WriterWebsite).Name
	var revoked [][]byte
	err := s.store.Transact(ctx, func(q schemas.Querier) error {
		var err error
		if revoked, err = q.RevokePermissionKeys(ctx, schemas.RevokePermissionKeysParams{Organization: &viewer.Organization, Permission: domain.Scim}); err != nil {
			return err
		}
		members, err := q.ChangeMemberSources(ctx, schemas.ChangeMemberSourcesParams{Organization: viewer.Organization, Current: synced, Target: manual})
		if err != nil {
			return err
		}
		groups, err := q.ChangeGroupSources(ctx, schemas.ChangeGroupSourcesParams{Organization: viewer.Organization, Current: synced, Target: manual})
		if err != nil {
			return err
		}
		memberships, err := q.ChangeMembershipSources(ctx, schemas.ChangeMembershipSourcesParams{Organization: viewer.Organization, Current: synced, Target: manual})
		if err != nil {
			return err
		}
		details := map[string]int64{"keys": int64(len(revoked)), "members": members, "groups": groups, "memberships": memberships}
		return record(ctx, q, audit{organization: viewer.Organization, actor: viewer, action: "iam.scim.stop", kind: "organization", target: viewer.Organization, details: details})
	})
	if err != nil {
		return fmt.Errorf("stop the sync: %w", err)
	}
	for _, hash := range revoked {
		s.callers.Remove(hex.EncodeToString(hash))
	}
	return nil
}

func (s *Services) Provisioning(ctx context.Context, key domain.Key) error {
	_, err := s.scim(ctx, key)
	return err
}
