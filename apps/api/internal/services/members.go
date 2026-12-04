package services

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"strings"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

type effects struct {
	q       schemas.Querier
	revoked [][]byte
}

func (e *effects) RevokeTokens(ctx context.Context, organization, email string) error {
	hashes, err := e.q.RevokeTokens(ctx, schemas.RevokeTokensParams{Organization: organization, Email: email})
	e.revoked = append(e.revoked, hashes...)
	return err
}

type change struct {
	actor    domain.Actor
	entry    schemas.SaveMemberParams
	previous *schemas.Member
	quiet    bool
	extra    map[string]any
}

func (s *Services) save(ctx context.Context, q schemas.Querier, e *effects, c change) error {
	if err := q.SaveMember(ctx, c.entry); err != nil {
		return err
	}
	deactivated := c.entry.Status == schemas.StatusInactive && (c.previous == nil || c.previous.Status == schemas.StatusActive)
	if deactivated && domain.Catalog.Members.Deactivate != nil {
		if err := domain.Catalog.Members.Deactivate(ctx, e, c.entry.Organization, c.entry.Email); err != nil {
			return err
		}
	}
	if c.quiet {
		return nil
	}
	action := "iam.members.update"
	if c.previous == nil {
		action = "iam.members.create"
	}
	details := map[string]any{
		"name": c.entry.Name, "unit": c.entry.Unit, "manager": c.entry.Manager, "timezone": c.entry.Timezone, "account": c.entry.Account,
		"status": c.entry.Status, "source": c.entry.Source, "external_id": c.entry.ExternalID, "attributes": unpack(c.entry.Attributes),
	}
	maps.Copy(details, c.extra)
	return record(ctx, q, audit{organization: c.entry.Organization, actor: c.actor, action: action, kind: "member", target: c.entry.Email, details: details})
}

func (s *Services) list(ctx context.Context, organization string, filter schemas.MembersParams) ([]models.Member, error) {
	filter.Organization = organization
	if filter.Paths == nil {
		filter.Paths = []string{}
	}
	if filter.Emails == nil {
		filter.Emails = []string{}
	}
	rows, err := s.store.Members(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list members: %w", err)
	}
	tree, err := s.tree(ctx, organization)
	if err != nil {
		return nil, err
	}
	list := make([]models.Member, 0, len(rows))
	for _, row := range rows {
		list = append(list, memberModel(row.Member, tree, row.Groups))
	}
	return list, nil
}

func (s *Services) Members(ctx context.Context, viewer domain.Viewer, in models.MembersInput) (models.Page[models.Member], error) {
	coverage, err := s.scope(ctx, viewer, domain.MembersRead)
	if err != nil {
		return models.Page[models.Member]{}, err
	}
	w, err := paging(in)
	if err != nil {
		return models.Page[models.Member]{}, err
	}
	tree, err := s.tree(ctx, viewer.Organization)
	if err != nil {
		return models.Page[models.Member]{}, err
	}
	within, err := paths(tree, in.Unit)
	if err != nil {
		return models.Page[models.Member]{}, err
	}
	filter := schemas.CountMembersParams{
		Organization: viewer.Organization,
		Whole:        coverage.Whole,
		Paths:        coverage.Paths(),
		Emails:       coverage.Emails(),
		Within:       within,
		Unassigned:   in.Unassigned,
		Statuses:     some(in.Status),
		Sources:      some(in.Source),
		Accounts:     some(in.Account),
		Pattern:      like(in.Q),
	}
	rows, err := s.store.MemberPage(ctx, schemas.MemberPageParams{
		Organization: filter.Organization, Whole: filter.Whole, Paths: filter.Paths, Emails: filter.Emails, Within: filter.Within, Unassigned: filter.Unassigned,
		Statuses: filter.Statuses, Sources: filter.Sources, Accounts: filter.Accounts, Pattern: filter.Pattern, Sort: in.Sort, Skip: w.offset, Size: w.limit,
	})
	if err != nil {
		return models.Page[models.Member]{}, fmt.Errorf("list members: %w", err)
	}
	total, err := s.store.CountMembers(ctx, filter)
	if err != nil {
		return models.Page[models.Member]{}, fmt.Errorf("count members: %w", err)
	}
	counts, err := s.store.MemberFacets(ctx, schemas.MemberFacetsParams{
		Organization: filter.Organization, Whole: filter.Whole, Paths: filter.Paths, Emails: filter.Emails, Within: filter.Within, Unassigned: filter.Unassigned,
		Statuses: filter.Statuses, Sources: filter.Sources, Accounts: filter.Accounts, Pattern: filter.Pattern,
	})
	if err != nil {
		return models.Page[models.Member]{}, fmt.Errorf("count members by field: %w", err)
	}
	items := make([]models.Member, 0, len(rows))
	for _, row := range rows {
		items = append(items, memberModel(row.Member, tree, row.Groups))
	}
	facets := grouped(in, counts, func(row schemas.MemberFacetsRow) (string, string, int64) { return row.Field, row.Value, row.Count })
	return paged(w, items, total, facets), s.exported(ctx, viewer, "iam.members.export", w, len(items))
}

func paths(tree domain.Tree, slugs []string) ([]string, error) {
	if len(slugs) == 0 {
		return nil, nil
	}
	found := make([]string, 0, len(slugs))
	for _, slug := range slugs {
		unit, ok := tree.Find(slug)
		if !ok {
			return nil, domain.Missing(fmt.Sprintf("Unit %s not found", slug))
		}
		found = append(found, unit.Path)
	}
	return found, nil
}

func (s *Services) SaveMember(ctx context.Context, viewer domain.Viewer, in models.MemberRequest) (models.Member, bool, error) {
	coverage, err := s.scope(ctx, viewer, domain.MembersWrite)
	if err != nil {
		return models.Member{}, false, err
	}
	email := strings.ToLower(in.Email)
	tree, err := s.tree(ctx, viewer.Organization)
	if err != nil {
		return models.Member{}, false, err
	}
	var unit *domain.Unit
	if in.Body.Unit != nil {
		found, ok := tree.Find(*in.Body.Unit)
		if !ok {
			return models.Member{}, false, domain.Invalid(fmt.Sprintf("Unit %s not found", *in.Body.Unit))
		}
		unit = &found
	}
	created := false
	e := &effects{}
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		e.q = q
		var previous *schemas.Member
		current, err := q.Member(ctx, schemas.MemberParams{Organization: viewer.Organization, Email: email})
		switch {
		case repositories.Missing(err):
			created = true
		case err != nil:
			return err
		default:
			if !coverage.Covers(memberTarget(current)) {
				return domain.Denial{Permission: domain.MembersWrite}
			}
			previous = &current.Member
		}
		timezone := in.Body.Timezone
		if timezone == "" {
			if timezone, err = s.timezone(ctx, q, viewer.Organization); err != nil {
				return err
			}
		}
		attributes := in.Body.Attributes
		if attributes == nil {
			attributes = map[string]string{}
		}
		entry := schemas.SaveMemberParams{
			Organization: viewer.Organization,
			Email:        email,
			Name:         strings.TrimSpace(in.Body.Name),
			Manager:      lower(in.Body.Manager),
			Timezone:     timezone,
			Account:      schemas.Account(cmp.Or(in.Body.Account, string(schemas.AccountNone))),
			Status:       schemas.Status(cmp.Or(in.Body.Status, string(schemas.StatusActive))),
			Source:       domain.Catalog.Writes(domain.WriterWebsite).Name,
			Attributes:   pack(attributes),
		}
		if unit != nil {
			entry.Unit = &unit.ID
		}
		if previous != nil {
			entry.Source, entry.ExternalID = previous.Source, previous.ExternalID
			if err := guard(*previous, entry); err != nil {
				return err
			}
		}
		if previous == nil || !same(previous.Unit, entry.Unit) {
			path := ""
			if unit != nil {
				path = unit.Path
			}
			if unit == nil && !coverage.Whole || unit != nil && !coverage.Unit(path) {
				return domain.Denial{Permission: domain.MembersWrite}
			}
		}
		if err := checkMember(entry, attributes); err != nil {
			return err
		}
		return s.save(ctx, q, e, change{actor: viewer, entry: entry, previous: previous})
	})
	if err != nil {
		return models.Member{}, false, fmt.Errorf("save %s: %w", email, err)
	}
	s.forget(e.revoked...)
	saved, err := s.list(ctx, viewer.Organization, schemas.MembersParams{Whole: true, Email: &email})
	if err != nil || len(saved) == 0 {
		return models.Member{}, created, err
	}
	return saved[0], created, nil
}

func (s *Services) SaveApplicationMember(ctx context.Context, key domain.Key, in models.ApplicationMemberRequest) (models.Member, bool, error) {
	if key.Level != domain.LevelOrganization || key.Organization != in.Organization {
		return models.Member{}, false, domain.Forbidden("The key cannot manage the members of this organization")
	}
	if err := s.can(ctx, key, domain.MembersWrite, domain.Target{}); err != nil {
		return models.Member{}, false, err
	}
	if in.Body.Admin != nil {
		if err := s.can(ctx, key, domain.BindingsWrite, domain.Target{}); err != nil {
			return models.Member{}, false, err
		}
	}
	email := strings.ToLower(in.Email)
	body := in.Body
	created := false
	e := &effects{}
	err := s.store.Transact(ctx, func(q schemas.Querier) error {
		e.q = q
		var previous *schemas.Member
		entry := schemas.SaveMemberParams{Organization: in.Organization, Email: email, Name: email[:strings.Index(email, "@")], Account: schemas.AccountNone,
			Status: schemas.StatusActive, Attributes: pack(map[string]string{})}
		current, err := q.Member(ctx, schemas.MemberParams{Organization: in.Organization, Email: email})
		switch {
		case repositories.Missing(err):
			created = true
			if entry.Timezone, err = s.timezone(ctx, q, in.Organization); err != nil {
				return err
			}
		case err != nil:
			return err
		default:
			previous = &current.Member
			if source, _ := domain.Catalog.Source(previous.Source); len(source.Owns) > 0 {
				return domain.Conflict(fmt.Sprintf("The member is maintained by %s", previous.Source))
			}
			entry = schemas.SaveMemberParams(*previous)
		}
		entry.Source = domain.Catalog.Writes(domain.WriterApplication).Name
		if body.Name != nil {
			entry.Name = strings.TrimSpace(*body.Name)
		}
		if body.Unit.Sent {
			entry.Unit = nil
			if !body.Unit.Null {
				tree, err := s.tree(ctx, in.Organization)
				if err != nil {
					return err
				}
				unit, err := s.ensure(ctx, q, key, newIndex(tree), body.Unit.Value)
				if err != nil {
					return err
				}
				entry.Unit = &unit.ID
			}
		}
		if body.Manager.Sent {
			entry.Manager = lower(body.Manager.Pointer())
		}
		if body.Timezone != nil {
			entry.Timezone = *body.Timezone
		}
		if body.Account != nil {
			entry.Account = schemas.Account(*body.Account)
		}
		if body.Status != nil {
			entry.Status = schemas.Status(*body.Status)
		}
		if body.ExternalID.Sent {
			entry.ExternalID = body.ExternalID.Pointer()
		}
		attributes := map[string]string{}
		_ = json.Unmarshal(entry.Attributes, &attributes)
		if body.Attributes.Sent {
			attributes = map[string]string{}
			if !body.Attributes.Null {
				attributes = body.Attributes.Value
			}
			entry.Attributes = pack(attributes)
		}
		if err := checkMember(entry, attributes); err != nil {
			return err
		}
		if err := s.save(ctx, q, e, change{actor: key, entry: entry, previous: previous}); err != nil {
			return err
		}
		if body.Admin != nil {
			return s.promote(ctx, q, key, in.Organization, email, *body.Admin)
		}
		return nil
	})
	if err != nil {
		return models.Member{}, false, fmt.Errorf("save %s: %w", email, err)
	}
	s.forget(e.revoked...)
	saved, err := s.list(ctx, in.Organization, schemas.MembersParams{Whole: true, Email: &email})
	if err != nil || len(saved) == 0 {
		return models.Member{}, created, err
	}
	return saved[0], created, nil
}

func (s *Services) promote(ctx context.Context, q schemas.Querier, actor domain.Actor, organization, email string, admin bool) error {
	entry := audit{organization: organization, actor: actor, action: "iam.bindings.create", kind: "binding"}
	if admin {
		id, err := q.CreateBinding(ctx, schemas.CreateBindingParams{Organization: organization, PrincipalType: domain.PrincipalUser, PrincipalID: email, Role: domain.RoleAdmin, ScopeType: domain.ScopeOrganization})
		if repositories.Missing(err) {
			return nil
		}
		if err != nil {
			return err
		}
		entry.target = fmt.Sprint(id)
	} else {
		id, err := q.Unbind(ctx, schemas.UnbindParams{Organization: organization, PrincipalType: domain.PrincipalUser, PrincipalID: email, Role: domain.RoleAdmin, ScopeType: domain.ScopeOrganization})
		if repositories.Missing(err) {
			return nil
		}
		if err != nil {
			return err
		}
		entry.action, entry.target = "iam.bindings.delete", fmt.Sprint(id)
	}
	entry.details = map[string]string{"principal": domain.PrincipalUser + ":" + email, "role": domain.RoleAdmin, "scope": domain.ScopeOrganization}
	return record(ctx, q, entry)
}

func guard(previous schemas.Member, entry schemas.SaveMemberParams) error {
	source, _ := domain.Catalog.Source(previous.Source)
	changed := map[string]bool{"name": previous.Name != entry.Name, "status": previous.Status != entry.Status}
	for field, differs := range changed {
		if differs && source.Owned(field) {
			return domain.Conflict(fmt.Sprintf("The %s of the member is maintained by %s", field, previous.Source))
		}
	}
	return nil
}

func checkMember(entry schemas.SaveMemberParams, attributes map[string]string) error {
	switch {
	case entry.Name == "":
		return domain.Invalid("The name is required")
	case !domain.ValidTimezone(entry.Timezone):
		return domain.Invalid(fmt.Sprintf("Unknown time zone %q", entry.Timezone))
	case !entry.Account.Valid():
		return domain.Invalid("The account must be none, team or api")
	case !entry.Status.Valid():
		return domain.Invalid("The status must be active or inactive")
	case entry.Manager != nil && !domain.ValidEmail(*entry.Manager):
		return domain.Invalid(fmt.Sprintf("%q is not an email address", *entry.Manager))
	}
	return domain.CheckAttributes(attributes)
}

func memberModel(m schemas.Member, tree domain.Tree, groups []string) models.Member {
	attributes := map[string]string{}
	_ = json.Unmarshal(m.Attributes, &attributes)
	if groups == nil {
		groups = []string{}
	}
	return models.Member{
		Email:      m.Email,
		Name:       m.Name,
		Unit:       slugs(tree, m.Unit),
		Manager:    m.Manager,
		Timezone:   m.Timezone,
		Account:    string(m.Account),
		Status:     string(m.Status),
		Source:     m.Source,
		ExternalID: m.ExternalID,
		Attributes: attributes,
		Groups:     groups,
	}
}

func slugs(tree domain.Tree, id *int64) *string {
	if id == nil {
		return nil
	}
	return new(tree.SlugPath(*id))
}

func lower(value *string) *string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	return new(strings.ToLower(strings.TrimSpace(*value)))
}

func same(a, b *int64) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}
