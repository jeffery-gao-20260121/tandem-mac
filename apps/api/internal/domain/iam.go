package domain

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

const (
	ScopeOrganization = "organization"
	ScopeUnit         = "unit"
	ScopeProject      = "project"
	ScopeSelf         = "self"
	ScopeReports      = "reports"
	ScopeSystem       = "system"
)

const (
	PrincipalUser  = "user"
	PrincipalGroup = "group"
	PrincipalKey   = "key"
)

const (
	RoleScim  = "scim"
	RoleLogin = "login"
)

const (
	SourceManual   = "manual"
	SourceExternal = "external"
	SourceSynced   = "synced"
)

const (
	WriterWebsite     = "website"
	WriterApplication = "application"
	WriterProvider    = "provider"
)

const (
	UnitsRead     = "iam.units.read"
	UnitsWrite    = "iam.units.write"
	MembersRead   = "iam.members.read"
	MembersWrite  = "iam.members.write"
	GroupsRead    = "iam.groups.read"
	GroupsWrite   = "iam.groups.write"
	ProjectsRead  = "iam.projects.read"
	ProjectsWrite = "iam.projects.write"
	RolesRead     = "iam.roles.read"
	RolesWrite    = "iam.roles.write"
	BindingsRead  = "iam.bindings.read"
	BindingsWrite = "iam.bindings.write"
	SettingsRead  = "iam.settings.read"
	SettingsWrite = "iam.settings.write"
	AuditsRead    = "iam.audits.read"
	KeysWrite     = "iam.keys.write"
	LinksWrite    = "iam.links.write"
	Scim          = "iam.scim"
	Organizations = "system.organizations.write"
	Erasure       = "system.organizations.delete"
	Keys          = "system.keys.write"
)

const (
	SystemMembersWrite = "system.members.write"
	SystemMembersRead  = "system.members.read"
)

var (
	everyone = []string{PrincipalUser, PrincipalGroup, PrincipalKey}
	humans   = []string{PrincipalUser, PrincipalGroup}
	slug     = regexp.MustCompile(`^[a-z0-9-]{1,64}$`)
	slugPath = regexp.MustCompile(`^[a-z0-9-]{1,64}(/[a-z0-9-]{1,64})*$`)
)

var iam = Registry{
	Permissions: []Permission{
		{UnitsRead, []string{ScopeOrganization, ScopeUnit}, everyone},
		{UnitsWrite, []string{ScopeOrganization, ScopeUnit}, everyone},
		{MembersRead, []string{ScopeOrganization, ScopeUnit, ScopeReports}, everyone},
		{MembersWrite, []string{ScopeOrganization, ScopeUnit, ScopeReports}, everyone},
		{GroupsRead, []string{ScopeOrganization}, everyone},
		{GroupsWrite, []string{ScopeOrganization}, everyone},
		{ProjectsRead, []string{ScopeOrganization, ScopeUnit, ScopeProject}, everyone},
		{ProjectsWrite, []string{ScopeOrganization, ScopeUnit, ScopeProject}, everyone},
		{RolesRead, []string{ScopeOrganization}, everyone},
		{RolesWrite, []string{ScopeOrganization}, everyone},
		{BindingsRead, []string{ScopeOrganization, ScopeUnit, ScopeProject}, everyone},
		{BindingsWrite, []string{ScopeOrganization, ScopeUnit, ScopeProject}, everyone},
		{SettingsRead, []string{ScopeOrganization, ScopeUnit, ScopeProject}, everyone},
		{SettingsWrite, []string{ScopeOrganization, ScopeUnit, ScopeProject}, everyone},
		{AuditsRead, []string{ScopeOrganization}, everyone},
		{KeysWrite, []string{ScopeOrganization, ScopeSelf}, everyone},
		{LinksWrite, []string{ScopeOrganization}, []string{PrincipalKey}},
		{Scim, []string{ScopeOrganization}, []string{PrincipalKey}},
		{Organizations, []string{ScopeSystem}, []string{PrincipalKey}},
		{Erasure, []string{ScopeSystem}, []string{PrincipalKey}},
		{Keys, []string{ScopeSystem}, []string{PrincipalKey}},
		{SystemMembersWrite, []string{ScopeSystem}, []string{PrincipalKey}},
		{SystemMembersRead, []string{ScopeSystem}, []string{PrincipalKey}},
	},
	Roles: []Role{{Slug: RoleScim, Permissions: []string{Scim}}, {Slug: RoleLogin, Permissions: []string{LinksWrite}}},
	Own:   []string{KeysWrite},
	Scopes: []ScopeType{
		{Name: ScopeOrganization, Resolve: func(Subject, Object) (Coverage, error) { return Coverage{Whole: true}, nil }},
		{Name: ScopeUnit, Object: ScopeUnit, Relative: true, Resolve: func(s Subject, o Object) (Coverage, error) {
			if o.ID != 0 {
				return Coverage{Units: []string{o.Path}}, nil
			}
			path, err := s.Unit()
			if err != nil || path == "" {
				return Coverage{}, err
			}
			return Coverage{Units: []string{path}}, nil
		}},
		{Name: ScopeProject, Object: ScopeProject, Resolve: func(_ Subject, o Object) (Coverage, error) {
			return Coverage{Projects: []int64{o.ID}}, nil
		}},
		{Name: ScopeSelf, Relative: true, Resolve: func(s Subject, _ Object) (Coverage, error) {
			return Coverage{Members: []string{s.Member()}}, nil
		}},
		{Name: ScopeReports, Relative: true, Resolve: func(s Subject, _ Object) (Coverage, error) {
			members, err := s.Reports()
			return Coverage{Members: members}, err
		}},
	},
	Sources: []Source{
		{Name: SourceManual, Writer: WriterWebsite},
		{Name: SourceExternal, Writer: WriterApplication},
		{Name: SourceSynced, Writer: WriterProvider, Owns: []string{"email", "name", "status", "external_id"}},
	},
}

type Coverage struct {
	Whole    bool
	Units    []string
	Members  []string
	Projects []int64
}

type Target struct {
	Units    []string
	Members  []string
	Projects []int64
}

type Scope struct {
	Type string
	ID   *int64
}

type Entitlement struct {
	Permissions []string
	Scope       Scope
	Coverage    Coverage
}

type Reference struct {
	Type  string
	Value string
}

func (c *Coverage) Add(other Coverage) {
	c.Whole = c.Whole || other.Whole
	c.Units = append(c.Units, other.Units...)
	c.Members = append(c.Members, other.Members...)
	c.Projects = append(c.Projects, other.Projects...)
}

func (c Coverage) Empty() bool {
	return !c.Whole && len(c.Units) == 0 && len(c.Members) == 0 && len(c.Projects) == 0
}

func (c Coverage) Unit(path string) bool {
	return c.Whole || path != "" && slices.ContainsFunc(c.Units, func(covered string) bool { return Within(path, covered) })
}

func (c Coverage) Covers(t Target) bool {
	return c.Whole ||
		slices.ContainsFunc(t.Units, c.Unit) ||
		slices.ContainsFunc(t.Members, func(member string) bool { return slices.Contains(c.Members, member) }) ||
		slices.ContainsFunc(t.Projects, func(id int64) bool { return slices.Contains(c.Projects, id) })
}

func (c Coverage) Paths() []string {
	if c.Units == nil {
		return []string{}
	}
	return c.Units
}

func (c Coverage) People() []string {
	if c.Members == nil {
		return []string{}
	}
	return c.Members
}

func (c Coverage) Identifiers() []int64 {
	if c.Projects == nil {
		return []int64{}
	}
	return c.Projects
}

func (t Target) Join(other Target) Target {
	return Target{
		Units:    append(slices.Clone(t.Units), other.Units...),
		Members:  append(slices.Clone(t.Members), other.Members...),
		Projects: append(slices.Clone(t.Projects), other.Projects...),
	}
}

func UnitTarget(path *string) Target {
	if path == nil || *path == "" {
		return Target{}
	}
	return Target{Units: []string{*path}}
}

func MemberTarget(member string, path *string) Target {
	return UnitTarget(path).Join(Target{Members: []string{member}})
}

func ProjectTarget(id int64, path *string) Target {
	return UnitTarget(path).Join(Target{Projects: []int64{id}})
}

func (s Scope) Relative() bool {
	scope, _ := Catalog.Scope(s.Type)
	return scope.Relative && s.ID == nil
}

func Within(path, ancestor string) bool {
	return path == ancestor || strings.HasPrefix(path, ancestor+".")
}

func ParseReference(text string, types ...string) (Reference, error) {
	name, value, valued := strings.Cut(text, ":")
	scope, known := Catalog.Scope(name)
	if !known || !slices.Contains(types, name) {
		return Reference{}, Invalid(fmt.Sprintf("%q must be one of %s, with a value where the type names an object", text, strings.Join(types, ", ")))
	}
	switch {
	case valued && scope.Object == "":
		return Reference{}, Invalid(fmt.Sprintf("%s takes no value", name))
	case !valued && scope.Object != "" && !scope.Relative:
		return Reference{}, Invalid(fmt.Sprintf("%s needs a value such as %s:<slug>", name, name))
	case valued && scope.Object == ScopeUnit && !ValidSlugPath(value):
		return Reference{}, Invalid(fmt.Sprintf("%q is not a unit slug path such as rd/platform", value))
	case valued && scope.Object == ScopeProject && !ValidSlug(value):
		return Reference{}, Invalid(fmt.Sprintf("%q is not a project slug", value))
	}
	return Reference{Type: name, Value: value}, nil
}

func (r Reference) String() string {
	if r.Value == "" {
		return r.Type
	}
	return r.Type + ":" + r.Value
}

func ValidSlug(value string) bool {
	return slug.MatchString(value)
}

func ValidSlugPath(value string) bool {
	return slugPath.MatchString(value)
}

func Slugify(text string) string {
	var b strings.Builder
	hyphen := false
	for _, r := range strings.ToLower(text) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
			hyphen = false
		case !hyphen && b.Len() > 0:
			b.WriteByte('-')
			hyphen = true
		}
	}
	result := strings.TrimRight(b.String(), "-")
	if len(result) > 64 {
		result = strings.TrimRight(result[:64], "-")
	}
	return result
}
