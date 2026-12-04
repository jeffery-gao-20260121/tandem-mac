package services

import (
	"cmp"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

const replaceMode = "replace"

var columns = []string{"email", "name", "unit", "manager", "timezone", "account", "status"}

type planned struct {
	entry    schemas.SaveMemberParams
	unit     string
	manager  string
	line     int
	previous *schemas.Member
}

type plan struct {
	result models.Import
	rows   []planned
}

type sheet struct {
	ctx      context.Context
	s        *Services
	viewer   domain.Viewer
	coverage domain.Coverage
	units    index
	timezone string
	allowed  map[string]bool
	emails   map[string]string
}

func (s *Services) PreviewImport(ctx context.Context, viewer domain.Viewer, in models.ImportInput) (models.Import, error) {
	coverage, err := s.scope(ctx, viewer, domain.MembersWrite)
	if err != nil {
		return models.Import{}, err
	}
	proposal, err := s.draft(ctx, s.store, viewer, coverage, in)
	return proposal.result, err
}

func (s *Services) Import(ctx context.Context, viewer domain.Viewer, in models.ImportInput) (models.Import, error) {
	coverage, err := s.scope(ctx, viewer, domain.MembersWrite)
	if err != nil {
		return models.Import{}, err
	}
	var proposal plan
	e := &effects{}
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		e.q = q
		drafted, err := s.draft(ctx, q, viewer, coverage, in)
		if err != nil {
			return err
		}
		proposal = drafted
		if issues := proposal.result.Issues; len(issues) > 0 {
			return domain.Invalid(fmt.Sprintf("The file has %d invalid rows, the first on line %d: %s", len(issues), issues[0].Line, issues[0].Message))
		}
		tree, err := s.tree(ctx, viewer.Organization)
		if err != nil {
			return err
		}
		units := newIndex(tree)
		counts := map[string]int{"unchanged": proposal.result.Unchanged, "units": len(proposal.result.Units)}
		saved := map[string]string{}
		for i := range proposal.rows {
			row := &proposal.rows[i]
			if row.unit != "" {
				unit, err := s.ensure(ctx, q, viewer, units, row.unit)
				if err != nil {
					return err
				}
				row.entry.Unit = &unit.ID
			}
			if row.entry.ID, err = s.save(ctx, q, e, change{actor: viewer, entry: row.entry, previous: row.previous, quiet: true}); err != nil {
				return err
			}
			saved[row.entry.Email] = row.entry.ID
		}
		for _, row := range proposal.rows {
			if row.manager == "" || row.entry.Manager != nil {
				continue
			}
			row.entry.Manager = new(saved[row.manager])
			if _, err := q.SaveMember(ctx, row.entry); err != nil {
				return err
			}
		}
		for _, item := range proposal.result.Changes {
			counts[item.Action]++
		}
		return record(ctx, q, audit{organization: viewer.Organization, actor: viewer, action: "iam.members.import", kind: "organization", target: viewer.Organization,
			details: map[string]any{"mode": in.Mode, "counts": counts}})
	})
	if err != nil {
		return models.Import{}, fmt.Errorf("import members: %w", err)
	}
	s.evict(e)
	return proposal.result, nil
}

func (s *Services) draft(ctx context.Context, q schemas.Querier, viewer domain.Viewer, coverage domain.Coverage, in models.ImportInput) (plan, error) {
	proposal := plan{result: models.Import{Changes: []models.Change{}, Units: []string{}, Issues: []models.Issue{}}}
	reader := csv.NewReader(strings.NewReader(strings.TrimPrefix(in.CSV, "\ufeff")))
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true
	header, err := reader.Read()
	if err != nil {
		return proposal, domain.Invalid("The CSV has no header row")
	}
	positions, issue := layout(header)
	if issue != "" {
		proposal.result.Issues = append(proposal.result.Issues, models.Issue{Line: 1, Message: issue})
		return proposal, nil
	}
	rows, err := q.Members(ctx, schemas.MembersParams{Organization: viewer.Organization, Whole: true, Paths: []string{}, Members: []string{}})
	if err != nil {
		return proposal, err
	}
	current := make(map[string]schemas.MembersRow, len(rows))
	emails := make(map[string]string, len(rows))
	for _, row := range rows {
		current[row.Member.Email], emails[row.Member.ID] = row, row.Member.Email
	}
	tree, err := s.tree(ctx, viewer.Organization)
	if err != nil {
		return proposal, err
	}
	timezone, err := s.timezone(ctx, q, viewer.Organization)
	if err != nil {
		return proposal, err
	}
	book := sheet{ctx: ctx, s: s, viewer: viewer, coverage: coverage, units: newIndex(tree), timezone: timezone, allowed: map[string]bool{}, emails: emails}
	listed := map[string]bool{}
	for {
		values, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		line, _ := reader.FieldPos(0)
		if err != nil {
			var parse *csv.ParseError
			if errors.As(err, &parse) {
				line = parse.Line
			}
			proposal.result.Issues = append(proposal.result.Issues, models.Issue{Line: line, Message: "The row cannot be parsed as CSV"})
			break
		}
		cell := func(column string) string {
			if index := positions[column]; index < len(values) {
				return strings.TrimSpace(values[index])
			}
			return ""
		}
		row, message := book.row(cell, current, tree)
		if message == "" && listed[row.entry.Email] {
			message = "The email appears more than once in the file"
		}
		if message != "" {
			proposal.result.Issues = append(proposal.result.Issues, models.Issue{Line: line, Message: message})
			continue
		}
		listed[row.entry.Email], row.line = true, line
		if row.unit != "" {
			if _, absent := book.units.missing(row.unit); len(absent) > 0 {
				segments := strings.Split(row.unit, "/")
				for i := len(segments) - len(absent); i < len(segments); i++ {
					if path := strings.Join(segments[:i+1], "/"); !slices.Contains(proposal.result.Units, path) {
						proposal.result.Units = append(proposal.result.Units, path)
					}
				}
			} else {
				unit := book.units[row.unit]
				row.entry.Unit, row.unit = &unit.ID, ""
			}
		}
		after := book.entry(row.entry, tree, row.unit)
		after.Manager = optional(row.manager)
		switch {
		case row.previous == nil:
			proposal.result.Changes = append(proposal.result.Changes, models.Change{Action: "create", Line: line, After: after})
		case row.unit == "" && (row.manager == "" || row.entry.Manager != nil) && unchanged(*row.previous, row.entry):
			proposal.result.Unchanged++
			continue
		default:
			before := book.entry(schemas.SaveMemberParams(*row.previous), tree, "")
			proposal.result.Changes = append(proposal.result.Changes, models.Change{Action: "update", Line: line, Before: &before, After: after})
		}
		proposal.rows = append(proposal.rows, row)
	}
	for _, row := range proposal.rows {
		switch {
		case row.manager == row.entry.Email:
			proposal.result.Issues = append(proposal.result.Issues, models.Issue{Line: row.line, Message: "A member cannot be their own manager"})
		case row.manager != "" && row.entry.Manager == nil && !listed[row.manager]:
			proposal.result.Issues = append(proposal.result.Issues, models.Issue{Line: row.line, Message: fmt.Sprintf("The manager %s is neither a member nor in the file", row.manager)})
		}
	}
	if in.Mode != replaceMode {
		return proposal, nil
	}
	for _, row := range rows {
		member := row.Member
		if listed[member.Email] || member.Status != schemas.StatusActive || member.Source != domain.SourceManual || !coverage.Covers(domain.MemberTarget(member.ID, row.Path)) {
			continue
		}
		entry := schemas.SaveMemberParams(member)
		before := book.entry(entry, tree, "")
		entry.Status = schemas.StatusInactive
		proposal.result.Changes = append(proposal.result.Changes, models.Change{Action: "deactivate", Before: &before, After: book.entry(entry, tree, "")})
		proposal.rows = append(proposal.rows, planned{entry: entry, previous: &member})
	}
	return proposal, nil
}

func (b sheet) row(cell func(string) string, current map[string]schemas.MembersRow, tree domain.Tree) (planned, string) {
	email := strings.ToLower(cell("email"))
	if !domain.ValidEmail(email) {
		return planned{}, fmt.Sprintf("%q is not an email address", email)
	}
	row := planned{entry: schemas.SaveMemberParams{Organization: b.viewer.Organization, Email: email, Source: domain.Catalog.Writes(domain.WriterWebsite).Name, Attributes: pack(map[string]string{})}}
	var owner domain.Source
	if existing, found := current[email]; found {
		if !b.coverage.Covers(domain.MemberTarget(existing.Member.ID, existing.Path)) {
			return row, "The member is outside your iam.members.write scope"
		}
		member := existing.Member
		row.previous, row.entry = &member, schemas.SaveMemberParams(member)
		owner, _ = domain.Catalog.Source(member.Source)
	}
	if !owner.Owned("name") {
		if row.entry.Name = cell("name"); row.entry.Name == "" {
			return row, "The name is empty"
		}
	}
	if !owner.Owned("status") {
		row.entry.Status = schemas.Status(cmp.Or(strings.ToLower(cell("status")), string(schemas.StatusActive)))
		if !row.entry.Status.Valid() {
			return row, fmt.Sprintf("Unknown status %q; use active or inactive", cell("status"))
		}
	}
	unit := cell("unit")
	row.entry.Unit = nil
	switch {
	case unit == "":
	case !domain.ValidSlugPath(unit):
		return row, fmt.Sprintf("%q is not a unit slug path such as rd/platform", unit)
	default:
		row.unit = unit
	}
	if message := b.place(row, tree); message != "" {
		return row, message
	}
	row.manager, row.entry.Manager = strings.ToLower(cell("manager")), nil
	if row.manager != "" && !domain.ValidEmail(row.manager) {
		return row, fmt.Sprintf("%q is not an email address", cell("manager"))
	}
	if manager, found := current[row.manager]; found {
		row.entry.Manager = &manager.Member.ID
	}
	row.entry.Timezone = cmp.Or(cell("timezone"), b.timezone)
	if !domain.ValidTimezone(row.entry.Timezone) {
		return row, fmt.Sprintf("Unknown time zone %q", row.entry.Timezone)
	}
	row.entry.Account = schemas.Account(cmp.Or(strings.ToLower(cell("account")), string(schemas.AccountNone)))
	if !row.entry.Account.Valid() {
		return row, fmt.Sprintf("Unknown account %q; use none, team or api", cell("account"))
	}
	return row, ""
}

func (b sheet) place(row planned, tree domain.Tree) string {
	previous := ""
	if row.previous != nil && row.previous.Unit != nil {
		previous = tree.SlugPath(*row.previous.Unit)
	}
	if row.previous != nil && previous == row.unit {
		return ""
	}
	if row.unit == "" {
		if !b.coverage.Whole {
			return "Only iam.members.write on the organization can leave a member unassigned"
		}
		return ""
	}
	parent, absent := b.units.missing(row.unit)
	if parent != nil && !b.coverage.Unit(parent.Path) || parent == nil && !b.coverage.Whole {
		return fmt.Sprintf("The unit %s is outside your iam.members.write scope", row.unit)
	}
	if len(absent) == 0 {
		return ""
	}
	key, target := "", domain.Target{}
	if parent != nil {
		key, target = parent.Path, domain.UnitTarget(&parent.Path)
	}
	allowed, checked := b.allowed[key]
	if !checked {
		allowed = b.s.can(b.ctx, b.viewer, domain.UnitsWrite, target) == nil
		b.allowed[key] = allowed
	}
	if !allowed {
		return fmt.Sprintf("Creating the unit %s needs iam.units.write on its nearest existing parent", row.unit)
	}
	return ""
}

func layout(header []string) (map[string]int, string) {
	positions := make(map[string]int, len(header))
	for index, name := range header {
		name = strings.ToLower(strings.TrimSpace(name))
		if !slices.Contains(columns, name) {
			return nil, fmt.Sprintf("Unknown column %q; the columns are %s", name, strings.Join(columns, ", "))
		}
		if _, repeated := positions[name]; repeated {
			return nil, fmt.Sprintf("The column %q appears twice", name)
		}
		positions[name] = index
	}
	for _, name := range columns {
		if _, present := positions[name]; !present {
			return nil, fmt.Sprintf("The column %q is missing; the columns are %s", name, strings.Join(columns, ", "))
		}
	}
	return positions, ""
}

func unchanged(previous schemas.Member, entry schemas.SaveMemberParams) bool {
	return previous.Name == entry.Name && same(previous.Unit, entry.Unit) && plain(previous.Manager) == plain(entry.Manager) &&
		previous.Timezone == entry.Timezone && previous.Account == entry.Account && previous.Status == entry.Status
}

func (b sheet) entry(entry schemas.SaveMemberParams, tree domain.Tree, pending string) models.Entry {
	unit := slugs(tree, entry.Unit)
	if pending != "" {
		unit = &pending
	}
	var manager *string
	if entry.Manager != nil {
		manager = optional(b.emails[*entry.Manager])
	}
	return models.Entry{Email: entry.Email, Name: entry.Name, Unit: unit, Manager: manager, Timezone: entry.Timezone, Account: string(entry.Account), Status: string(entry.Status)}
}
