package services

import (
	"cmp"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

type effects struct {
	q       schemas.Querier
	revoked [][]byte
	keys    [][]byte
}

func (e *effects) RevokeTokens(ctx context.Context, organization, member string) error {
	hashes, err := e.q.RevokeTokens(ctx, schemas.RevokeTokensParams{Organization: organization, Member: member})
	e.revoked = append(e.revoked, hashes...)
	return err
}

func (s *Services) evict(e *effects) {
	s.forget(e.revoked...)
	for _, hash := range e.keys {
		s.callers.Remove(hex.EncodeToString(hash))
	}
}

type change struct {
	actor    domain.Actor
	entry    schemas.SaveMemberParams
	previous *schemas.Member
	quiet    bool
	extra    map[string]any
}

type listing struct {
	actor  domain.Actor
	input  any
	sort   string
	tree   domain.Tree
	filter schemas.CountMembersParams
}

type editing struct {
	id    string
	email string
	body  models.MemberInput
}

type duty struct {
	system string
	own    string
}

type amendment struct {
	q       schemas.Querier
	key     domain.Key
	profile models.MemberProfile
}

type assignment struct {
	q            schemas.Querier
	actor        domain.Actor
	organization string
	member       string
	source       string
}

type grant struct {
	Role      string  `json:"role"`
	ScopeType string  `json:"scope_type"`
	ScopeID   *int64  `json:"scope_id"`
	Project   *string `json:"project"`
	Source    string  `json:"source"`
}

var (
	reading = duty{system: domain.SystemMembersRead, own: domain.MembersRead}
	writing = duty{system: domain.SystemMembersWrite, own: domain.MembersWrite}
)

func (s *Services) save(ctx context.Context, q schemas.Querier, e *effects, c change) (string, error) {
	if c.previous != nil && reflect.DeepEqual(schemas.SaveMemberParams(*c.previous), c.entry) {
		return c.previous.ID, nil
	}
	id, err := q.SaveMember(ctx, c.entry)
	if err != nil {
		return "", err
	}
	if c.entry.Status == schemas.StatusInactive && (c.previous == nil || c.previous.Status == schemas.StatusActive) {
		hashes, err := q.RevokeMemberKeys(ctx, schemas.RevokeMemberKeysParams{Organization: &c.entry.Organization, Member: &id})
		if err != nil {
			return "", err
		}
		e.keys = append(e.keys, hashes...)
		if domain.Catalog.Members.Deactivate != nil {
			if err := domain.Catalog.Members.Deactivate(ctx, e, c.entry.Organization, id); err != nil {
				return "", err
			}
		}
	}
	if c.quiet {
		return id, nil
	}
	action := "iam.members.update"
	if c.previous == nil {
		action = "iam.members.create"
	}
	details := map[string]any{
		"email": c.entry.Email, "name": c.entry.Name, "unit": c.entry.Unit, "manager": c.entry.Manager, "timezone": c.entry.Timezone, "account": c.entry.Account,
		"status": c.entry.Status, "source": c.entry.Source, "external_id": c.entry.ExternalID, "attributes": unpack[any](c.entry.Attributes),
	}
	maps.Copy(details, c.extra)
	return id, record(ctx, q, audit{organization: c.entry.Organization, actor: c.actor, action: action, kind: "member", target: id, details: details})
}

func (s *Services) list(ctx context.Context, organization string, filter schemas.MembersParams) ([]models.Member, error) {
	filter.Organization = organization
	if filter.Paths == nil {
		filter.Paths = []string{}
	}
	if filter.Members == nil {
		filter.Members = []string{}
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
		list = append(list, memberModel(row.Member, row.ManagerName, row.Groups, row.Bindings, tree))
	}
	return list, nil
}

func (s *Services) found(ctx context.Context, organization, id string) (models.Member, error) {
	members, err := s.list(ctx, organization, schemas.MembersParams{Whole: true, ID: &id})
	if err != nil {
		return models.Member{}, err
	}
	if len(members) == 0 {
		return models.Member{}, domain.Missing("The member is not in this organization")
	}
	return members[0], nil
}

func (s *Services) Members(ctx context.Context, viewer domain.Viewer, in models.MembersInput) (models.Page[models.Member], error) {
	coverage, err := s.scope(ctx, viewer, domain.MembersRead)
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
	return s.enumerate(ctx, listing{actor: viewer, input: in, sort: in.Sort, tree: tree, filter: schemas.CountMembersParams{
		Organization: viewer.Organization,
		Whole:        coverage.Whole,
		Paths:        coverage.Paths(),
		Members:      coverage.People(),
		Within:       within,
		Unassigned:   in.Unassigned,
		Statuses:     some(in.Status),
		Sources:      some(in.Source),
		Accounts:     some(in.Account),
		Pattern:      like(in.Q),
	}})
}

func (s *Services) ApplicationMembers(ctx context.Context, key domain.Key, in models.ApplicationMembersInput) (models.Page[models.Member], error) {
	if err := s.authorize(ctx, key, in.Organization, reading); err != nil {
		return models.Page[models.Member]{}, err
	}
	tree, err := s.tree(ctx, in.Organization)
	if err != nil {
		return models.Page[models.Member]{}, err
	}
	emails := make([]string, 0, len(in.Email))
	for _, email := range in.Email {
		emails = append(emails, strings.ToLower(strings.TrimSpace(email)))
	}
	return s.enumerate(ctx, listing{actor: key, input: in, sort: in.Sort, tree: tree, filter: schemas.CountMembersParams{
		Organization: in.Organization,
		Whole:        true,
		Paths:        []string{},
		Members:      []string{},
		Statuses:     some(in.Status),
		Sources:      some(in.Source),
		Emails:       some(emails),
		Externals:    some(in.ExternalID),
	}})
}

func (s *Services) enumerate(ctx context.Context, l listing) (models.Page[models.Member], error) {
	w, err := paging(l.input)
	if err != nil {
		return models.Page[models.Member]{}, err
	}
	f := l.filter
	rows, err := s.store.MemberPage(ctx, schemas.MemberPageParams{
		Organization: f.Organization, Whole: f.Whole, Paths: f.Paths, Members: f.Members, Within: f.Within, Unassigned: f.Unassigned, Statuses: f.Statuses,
		Sources: f.Sources, Accounts: f.Accounts, Emails: f.Emails, Externals: f.Externals, Pattern: f.Pattern, Sort: l.sort, Skip: w.offset, Size: w.limit,
	})
	if err != nil {
		return models.Page[models.Member]{}, fmt.Errorf("list members: %w", err)
	}
	total, err := s.store.CountMembers(ctx, f)
	if err != nil {
		return models.Page[models.Member]{}, fmt.Errorf("count members: %w", err)
	}
	counts, err := s.store.MemberFacets(ctx, schemas.MemberFacetsParams{
		Organization: f.Organization, Whole: f.Whole, Paths: f.Paths, Members: f.Members, Within: f.Within, Unassigned: f.Unassigned, Emails: f.Emails,
		Externals: f.Externals, Pattern: f.Pattern, Sources: f.Sources, Accounts: f.Accounts, Statuses: f.Statuses,
	})
	if err != nil {
		return models.Page[models.Member]{}, fmt.Errorf("count members by field: %w", err)
	}
	items := make([]models.Member, 0, len(rows))
	for _, row := range rows {
		items = append(items, memberModel(row.Member, row.ManagerName, row.Groups, row.Bindings, l.tree))
	}
	facets := grouped(l.input, counts, func(row schemas.MemberFacetsRow) (string, string, int64) { return row.Field, row.Value, row.Count })
	return paged(w, items, total, facets), s.exported(ctx, audit{organization: f.Organization, actor: l.actor, action: "iam.members.export"}, w, len(items))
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

func (s *Services) CreateMember(ctx context.Context, viewer domain.Viewer, in models.NewMember) (models.Member, error) {
	return s.edit(ctx, viewer, editing{email: strings.ToLower(in.Email), body: in.MemberInput})
}

func (s *Services) UpdateMember(ctx context.Context, viewer domain.Viewer, in models.MemberRequest) (models.Member, error) {
	return s.edit(ctx, viewer, editing{id: in.Member, body: in.Body})
}

func (s *Services) edit(ctx context.Context, viewer domain.Viewer, in editing) (models.Member, error) {
	coverage, err := s.scope(ctx, viewer, domain.MembersWrite)
	if err != nil {
		return models.Member{}, err
	}
	tree, err := s.tree(ctx, viewer.Organization)
	if err != nil {
		return models.Member{}, err
	}
	body := in.body
	var unit *domain.Unit
	if body.Unit != nil {
		found, ok := tree.Find(*body.Unit)
		if !ok {
			return models.Member{}, domain.Invalid(fmt.Sprintf("Unit %s not found", *body.Unit))
		}
		unit = &found
	}
	e := &effects{}
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		e.q = q
		var previous *schemas.Member
		if in.id == "" {
			if _, err := q.Member(ctx, schemas.MemberParams{Organization: viewer.Organization, Email: &in.email}); err == nil {
				return domain.Conflict(fmt.Sprintf("%s is already a member of this organization", in.email))
			} else if !repositories.Missing(err) {
				return err
			}
		} else {
			current, err := q.Member(ctx, schemas.MemberParams{Organization: viewer.Organization, ID: &in.id})
			if repositories.Missing(err) {
				return domain.Missing("The member is not in this organization")
			}
			if err != nil {
				return err
			}
			if !coverage.Covers(memberTarget(current)) {
				return domain.Denial{Permission: domain.MembersWrite}
			}
			previous, in.email = &current.Member, current.Member.Email
		}
		timezone := body.Timezone
		if timezone == "" {
			if timezone, err = s.timezone(ctx, q, viewer.Organization); err != nil {
				return err
			}
		}
		attributes := body.Attributes
		if attributes == nil {
			attributes = map[string]string{}
		}
		entry := schemas.SaveMemberParams{
			Organization: viewer.Organization,
			Email:        in.email,
			Name:         strings.TrimSpace(body.Name),
			Manager:      body.Manager,
			Timezone:     timezone,
			Account:      schemas.Account(cmp.Or(body.Account, string(schemas.AccountNone))),
			Status:       schemas.Status(cmp.Or(body.Status, string(schemas.StatusActive))),
			Source:       domain.Catalog.Writes(domain.WriterWebsite).Name,
			Attributes:   pack(attributes),
		}
		if unit != nil {
			entry.Unit = &unit.ID
		}
		if previous != nil {
			entry.ID, entry.Source, entry.ExternalID = previous.ID, previous.Source, previous.ExternalID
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
		if err := s.check(ctx, q, entry, attributes); err != nil {
			return err
		}
		in.id, err = s.save(ctx, q, e, change{actor: viewer, entry: entry, previous: previous})
		return err
	})
	if err != nil {
		return models.Member{}, fmt.Errorf("save %s: %w", in.email, err)
	}
	s.evict(e)
	return s.found(ctx, viewer.Organization, in.id)
}

func (s *Services) RegisterMember(ctx context.Context, key domain.Key, in models.MemberRegistrationRequest) (models.Member, bool, error) {
	if err := s.authorize(ctx, key, in.Organization, writing); err != nil {
		return models.Member{}, false, err
	}
	if err := s.binds(ctx, key, in.Body.Roles); err != nil {
		return models.Member{}, false, err
	}
	email := strings.ToLower(strings.TrimSpace(in.Body.Email))
	if !domain.ValidEmail(email) {
		return models.Member{}, false, domain.Invalid(fmt.Sprintf("%q is not an email address", in.Body.Email))
	}
	external := strings.TrimSpace(in.Body.ExternalID)
	created := false
	var id string
	e := &effects{}
	err := s.store.Transact(ctx, func(q schemas.Querier) error {
		e.q = q
		var previous *schemas.Member
		current, err := q.Member(ctx, schemas.MemberParams{Organization: in.Organization, ExternalID: &external})
		if repositories.Missing(err) {
			current, err = q.Member(ctx, schemas.MemberParams{Organization: in.Organization, Email: &email})
			if err == nil && current.Member.ExternalID != nil {
				return domain.Conflict(fmt.Sprintf("%s belongs to a member with another external_id", email))
			}
		}
		switch {
		case repositories.Missing(err):
			created = true
		case err != nil:
			return err
		default:
			previous = &current.Member
		}
		entry := schemas.SaveMemberParams{Organization: in.Organization, Name: email[:strings.Index(email, "@")], Account: schemas.AccountNone,
			Status: schemas.StatusActive, Attributes: pack(map[string]string{})}
		if previous == nil {
			if entry.Timezone, err = s.timezone(ctx, q, in.Organization); err != nil {
				return err
			}
		} else {
			if source, _ := domain.Catalog.Source(previous.Source); len(source.Owns) > 0 {
				return domain.Conflict(fmt.Sprintf("The member is maintained by %s", previous.Source))
			}
			entry = schemas.SaveMemberParams(*previous)
		}
		if err := s.claim(ctx, q, &entry, email); err != nil {
			return err
		}
		entry.ExternalID, entry.Source = &external, domain.Catalog.Writes(domain.WriterApplication).Name
		if err := s.amend(ctx, amendment{q: q, key: key, profile: in.Body.MemberProfile}, &entry); err != nil {
			return err
		}
		if id, err = s.save(ctx, q, e, change{actor: key, entry: entry, previous: previous}); err != nil {
			return err
		}
		if in.Body.Roles == nil {
			return nil
		}
		return s.assign(ctx, assignment{q: q, actor: key, organization: in.Organization, member: id, source: entry.Source}, in.Body.Roles)
	})
	if repositories.Duplicate(err) {
		return models.Member{}, false, domain.Conflict("Another request registered this member at the same time; try again")
	}
	if err != nil {
		return models.Member{}, false, fmt.Errorf("register %s: %w", email, err)
	}
	s.evict(e)
	member, err := s.found(ctx, in.Organization, id)
	return member, created, err
}

func (s *Services) UpdateApplicationMember(ctx context.Context, key domain.Key, in models.MemberPatchRequest) (models.Member, error) {
	if err := s.authorize(ctx, key, in.Organization, writing); err != nil {
		return models.Member{}, err
	}
	if err := s.binds(ctx, key, in.Body.Roles); err != nil {
		return models.Member{}, err
	}
	e := &effects{}
	err := s.store.Transact(ctx, func(q schemas.Querier) error {
		e.q = q
		current, err := q.Member(ctx, schemas.MemberParams{Organization: in.Organization, ID: &in.Member})
		if repositories.Missing(err) {
			return domain.Missing("The member is not in this organization")
		}
		if err != nil {
			return err
		}
		previous := &current.Member
		if source, _ := domain.Catalog.Source(previous.Source); len(source.Owns) > 0 {
			return domain.Conflict(fmt.Sprintf("The member is maintained by %s", previous.Source))
		}
		entry := schemas.SaveMemberParams(*previous)
		entry.Source = domain.Catalog.Writes(domain.WriterApplication).Name
		if in.Body.Email != nil {
			email := strings.ToLower(strings.TrimSpace(*in.Body.Email))
			if !domain.ValidEmail(email) {
				return domain.Invalid(fmt.Sprintf("%q is not an email address", *in.Body.Email))
			}
			if err := s.claim(ctx, q, &entry, email); err != nil {
				return err
			}
		}
		if err := s.amend(ctx, amendment{q: q, key: key, profile: in.Body.MemberProfile}, &entry); err != nil {
			return err
		}
		if _, err := s.save(ctx, q, e, change{actor: key, entry: entry, previous: previous}); err != nil {
			return err
		}
		if in.Body.Roles == nil {
			return nil
		}
		return s.assign(ctx, assignment{q: q, actor: key, organization: in.Organization, member: in.Member, source: entry.Source}, in.Body.Roles)
	})
	if err != nil {
		return models.Member{}, fmt.Errorf("update the member %s: %w", in.Member, err)
	}
	s.evict(e)
	return s.found(ctx, in.Organization, in.Member)
}

func (s *Services) claim(ctx context.Context, q schemas.Querier, entry *schemas.SaveMemberParams, email string) error {
	if entry.Email == email {
		return nil
	}
	if _, err := q.Member(ctx, schemas.MemberParams{Organization: entry.Organization, Email: &email}); err == nil {
		return domain.Conflict(fmt.Sprintf("%s belongs to another member", email))
	} else if !repositories.Missing(err) {
		return err
	}
	entry.Email = email
	return nil
}

func (s *Services) amend(ctx context.Context, a amendment, entry *schemas.SaveMemberParams) error {
	p := a.profile
	if p.Name != nil {
		entry.Name = strings.TrimSpace(*p.Name)
	}
	if p.Unit.Sent {
		entry.Unit = nil
		if !p.Unit.Null {
			tree, err := s.tree(ctx, entry.Organization)
			if err != nil {
				return err
			}
			unit, err := s.ensure(ctx, a.q, a.key, newIndex(tree), p.Unit.Value)
			if errors.Is(err, domain.ErrForbidden) {
				return domain.Invalid(fmt.Sprintf("Unit %s does not exist, and creating it needs iam.units.write", p.Unit.Value))
			}
			if err != nil {
				return err
			}
			entry.Unit = &unit.ID
		}
	}
	if p.Manager.Sent {
		entry.Manager = p.Manager.Pointer()
	}
	if p.Timezone != nil {
		entry.Timezone = *p.Timezone
	}
	if p.Account != nil {
		entry.Account = schemas.Account(*p.Account)
	}
	if p.Status != nil {
		entry.Status = schemas.Status(*p.Status)
	}
	attributes := map[string]string{}
	_ = json.Unmarshal(entry.Attributes, &attributes)
	if p.Attributes.Sent {
		attributes = map[string]string{}
		if !p.Attributes.Null {
			attributes = p.Attributes.Value
		}
		entry.Attributes = pack(attributes)
	}
	return s.check(ctx, a.q, *entry, attributes)
}

func (s *Services) authorize(ctx context.Context, key domain.Key, organization string, d duty) error {
	switch {
	case key.Level == domain.LevelSystem:
		if err := s.can(ctx, key, d.system, domain.Target{}); err != nil {
			return err
		}
		if _, err := s.store.Organization(ctx, organization); repositories.Missing(err) {
			return domain.Missing("Organization not found")
		} else if err != nil {
			return fmt.Errorf("find the organization: %w", err)
		}
		return nil
	case key.Level == domain.LevelOrganization && key.Organization == organization:
		return s.can(ctx, key, d.own, domain.Target{})
	}
	return domain.Forbidden("The key cannot manage the members of this organization")
}

func (s *Services) binds(ctx context.Context, key domain.Key, roles []string) error {
	if roles == nil || key.Level == domain.LevelSystem {
		return nil
	}
	return s.can(ctx, key, domain.BindingsWrite, domain.Target{})
}

func (s *Services) assign(ctx context.Context, a assignment, roles []string) error {
	available, err := s.permissions(ctx, a.organization)
	if err != nil {
		return err
	}
	wanted := slices.Compact(slices.Sorted(slices.Values(roles)))
	for _, role := range wanted {
		permissions, known := available[role]
		if !known || len(domain.Catalog.Effective(permissions, domain.ScopeOrganization, domain.PrincipalUser)) == 0 {
			return domain.Invalid(fmt.Sprintf("Role %s does not exist or cannot be bound on the organization", role))
		}
	}
	current, err := a.q.Grants(ctx, schemas.GrantsParams{Organization: a.organization, PrincipalType: domain.PrincipalUser, PrincipalID: a.member,
		ScopeType: domain.ScopeOrganization, Source: a.source})
	if err != nil {
		return err
	}
	held := map[string]bool{}
	for _, row := range current {
		held[row.Role] = true
		if slices.Contains(wanted, row.Role) {
			continue
		}
		if _, err := a.q.DeleteBinding(ctx, schemas.DeleteBindingParams{Organization: a.organization, ID: row.ID}); err != nil {
			return err
		}
		if err := record(ctx, a.q, a.audit("iam.bindings.delete", row.ID, row.Role)); err != nil {
			return err
		}
	}
	for _, role := range wanted {
		if !held[role] {
			if err := s.bind(ctx, a, role); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Services) bind(ctx context.Context, a assignment, role string) error {
	id, err := a.q.CreateBinding(ctx, schemas.CreateBindingParams{Organization: a.organization, PrincipalType: domain.PrincipalUser, PrincipalID: a.member, Role: role,
		ScopeType: domain.ScopeOrganization, Source: a.source})
	if repositories.Missing(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return record(ctx, a.q, a.audit("iam.bindings.create", id, role))
}

func (a assignment) audit(action string, id int64, role string) audit {
	details := map[string]string{"principal": domain.PrincipalUser + ":" + a.member, "role": role, "scope": domain.ScopeOrganization, "source": a.source}
	return audit{organization: a.organization, actor: a.actor, action: action, kind: "binding", target: fmt.Sprint(id), details: details}
}

func guard(previous schemas.Member, entry schemas.SaveMemberParams) error {
	source, _ := domain.Catalog.Source(previous.Source)
	changed := map[string]bool{"email": previous.Email != entry.Email, "name": previous.Name != entry.Name, "status": previous.Status != entry.Status}
	for field, differs := range changed {
		if differs && source.Owned(field) {
			return domain.Conflict(fmt.Sprintf("The %s of the member is maintained by %s", field, previous.Source))
		}
	}
	return nil
}

func (s *Services) check(ctx context.Context, q schemas.Querier, entry schemas.SaveMemberParams, attributes map[string]string) error {
	switch {
	case entry.Name == "":
		return domain.Invalid("The name is required")
	case !domain.ValidTimezone(entry.Timezone):
		return domain.Invalid(fmt.Sprintf("Unknown time zone %q", entry.Timezone))
	case !entry.Account.Valid():
		return domain.Invalid("The account must be none, team or api")
	case !entry.Status.Valid():
		return domain.Invalid("The status must be active or inactive")
	case entry.Manager != nil && *entry.Manager == entry.ID:
		return domain.Invalid("A member cannot be their own manager")
	case entry.Manager != nil:
		if _, err := q.Member(ctx, schemas.MemberParams{Organization: entry.Organization, ID: entry.Manager}); repositories.Missing(err) {
			return domain.Invalid("The manager is not a member of this organization")
		} else if err != nil {
			return err
		}
	}
	return domain.CheckAttributes(attributes)
}

func memberModel(m schemas.Member, manager *string, groups []string, bindings []byte, tree domain.Tree) models.Member {
	attributes := map[string]string{}
	_ = json.Unmarshal(m.Attributes, &attributes)
	if groups == nil {
		groups = []string{}
	}
	var grants []grant
	_ = json.Unmarshal(bindings, &grants)
	member := models.Member{
		ID:          m.ID,
		Email:       m.Email,
		Name:        m.Name,
		Unit:        slugs(tree, m.Unit),
		Manager:     m.Manager,
		ManagerName: manager,
		Timezone:    m.Timezone,
		Account:     string(m.Account),
		Status:      string(m.Status),
		Source:      m.Source,
		ExternalID:  m.ExternalID,
		Attributes:  attributes,
		Groups:      groups,
		Bindings:    make([]models.MemberBinding, 0, len(grants)),
	}
	for _, g := range grants {
		member.Bindings = append(member.Bindings, models.MemberBinding{Role: g.Role, Scope: refer(tree, domain.Scope{Type: g.ScopeType, ID: g.ScopeID}, plain(g.Project)), Source: g.Source})
	}
	return member
}

func slugs(tree domain.Tree, id *int64) *string {
	if id == nil {
		return nil
	}
	return new(tree.SlugPath(*id))
}

func same(a, b *int64) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}
