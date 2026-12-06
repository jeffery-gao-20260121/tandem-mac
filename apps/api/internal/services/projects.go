package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

const (
	statusActive   = "active"
	statusArchived = "archived"
	unattributed   = "none"
)

func (s *Services) Projects(ctx context.Context, viewer domain.Viewer, in models.ProjectsInput) (models.Page[models.Project], error) {
	return projectCatalog.browse(ctx, s, browsing{viewer: viewer, input: in, action: "iam.projects.export"}, func() ([]models.Project, error) {
		coverage, err := s.scope(ctx, viewer, domain.ProjectsRead)
		if err != nil {
			return nil, err
		}
		tree, err := s.tree(ctx, viewer.Organization)
		if err != nil {
			return nil, err
		}
		rows, err := s.store.Projects(ctx, schemas.ProjectsParams{Organization: viewer.Organization, Whole: coverage.Whole, Paths: coverage.Paths(), Projects: coverage.Identifiers()})
		if err != nil {
			return nil, fmt.Errorf("list the projects: %w", err)
		}
		rules, err := s.store.Rules(ctx, schemas.RulesParams{Organization: viewer.Organization})
		if err != nil {
			return nil, fmt.Errorf("list the rules: %w", err)
		}
		spent, err := s.spending(ctx, viewer, tree, rows)
		if err != nil {
			return nil, err
		}
		list := make([]models.Project, 0, len(rows))
		for _, row := range rows {
			item := projectModel(row.Project, tree)
			if value, visible := spent[row.Project.ID]; visible {
				item.Spent = &value
			}
			for _, rule := range rules {
				if rule.Project == row.Project.ID {
					item.Rules = append(item.Rules, ruleModel(rule))
				}
			}
			list = append(list, item)
		}
		return list, nil
	})
}

func (s *Services) spending(ctx context.Context, actor domain.Actor, tree domain.Tree, rows []schemas.ProjectsRow) (map[int64]float64, error) {
	organization := tenant(actor)
	readers, err := s.coverage(ctx, actor, domain.ReportsRead)
	if err != nil {
		return nil, err
	}
	values, err := s.values(ctx, s.store, organization)
	if err != nil {
		return nil, err
	}
	now := s.now()
	query := schemas.SpentParams{Organization: organization}
	for _, row := range rows {
		if !readers.Covers(domain.ProjectTarget(row.Project.ID, row.Path)) {
			continue
		}
		location, err := zone(domain.Effective(values, domain.Chain(&row.Project.ID, plain(row.Path))))
		if err != nil {
			return nil, err
		}
		local := now.In(location)
		first := time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, location)
		query.Projects = append(query.Projects, row.Project.ID)
		query.Sinces = append(query.Sinces, first)
		query.Untils = append(query.Untils, first.AddDate(0, 1, 0))
	}
	spent := make(map[int64]float64, len(query.Projects))
	for _, id := range query.Projects {
		spent[id] = 0
	}
	if len(query.Projects) == 0 {
		return spent, nil
	}
	sums, err := s.store.Spent(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("sum this month's cost of the projects: %w", err)
	}
	for _, sum := range sums {
		spent[sum.Project] = sum.Cost
	}
	return spent, nil
}

func zone(resolved map[string]domain.Resolved) (*time.Location, error) {
	var name string
	if err := json.Unmarshal(resolved[domain.ReportTimezone].Value, &name); err != nil {
		return nil, fmt.Errorf("read %s: %w", domain.ReportTimezone, err)
	}
	location, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("load %s %q: %w", domain.ReportTimezone, name, err)
	}
	return location, nil
}

func (s *Services) CreateProject(ctx context.Context, viewer domain.Viewer, in models.ProjectInput) (models.Project, error) {
	if err := admitted(viewer); err != nil {
		return models.Project{}, err
	}
	if in.Slug == unattributed {
		return models.Project{}, domain.Invalid("none is reserved for unattributed turns")
	}
	tree, err := s.tree(ctx, viewer.Organization)
	if err != nil {
		return models.Project{}, err
	}
	unit, target, err := owner(tree, in.Unit)
	if err != nil {
		return models.Project{}, err
	}
	if err := s.can(ctx, viewer, domain.ProjectsWrite, target); err != nil {
		return models.Project{}, err
	}
	added, err := ruleset(viewer.Organization, in.Rules)
	if err != nil {
		return models.Project{}, err
	}
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		id, err := q.CreateProject(ctx, schemas.CreateProjectParams{Organization: viewer.Organization, Slug: in.Slug, Name: strings.TrimSpace(in.Name),
			Kind: strings.TrimSpace(in.Kind), Unit: unit, Budget: in.Budget})
		if repositories.Duplicate(err) {
			return domain.Conflict(fmt.Sprintf("A project with the slug %s already exists", in.Slug))
		}
		if err != nil {
			return err
		}
		added.Project = id
		if err := q.AddRules(ctx, added); err != nil {
			return err
		}
		if err := q.RequestReattribution(ctx, viewer.Organization); err != nil {
			return err
		}
		return record(ctx, q, audit{organization: viewer.Organization, actor: viewer, action: "iam.projects.create", kind: "project", target: fmt.Sprint(id), details: in})
	})
	if err != nil {
		return models.Project{}, fmt.Errorf("create the project %s: %w", in.Slug, err)
	}
	return s.single(ctx, viewer, in.Slug)
}

func (s *Services) UpdateProject(ctx context.Context, viewer domain.Viewer, in models.ProjectUpdate) (models.Project, error) {
	current, tree, err := s.editable(ctx, viewer, in.Project)
	if err != nil {
		return models.Project{}, err
	}
	project := current.Project
	next := schemas.UpdateProjectParams{Organization: viewer.Organization, ID: project.ID, Name: project.Name, Kind: project.Kind, Unit: project.Unit, Budget: project.Budget, Archived: project.Archived}
	patch := in.Body
	if patch.Name != nil {
		next.Name = strings.TrimSpace(*patch.Name)
	}
	if patch.Kind != nil {
		next.Kind = strings.TrimSpace(*patch.Kind)
	}
	if patch.Budget.Sent {
		next.Budget = patch.Budget.Pointer()
	}
	if patch.Unit.Sent {
		unit, target, err := owner(tree, patch.Unit.Pointer())
		if err != nil {
			return models.Project{}, err
		}
		if err := s.can(ctx, viewer, domain.ProjectsWrite, target); err != nil {
			return models.Project{}, err
		}
		next.Unit = unit
	}
	action := "iam.projects.update"
	if patch.Status != nil {
		switch archived := *patch.Status == statusArchived; {
		case archived && project.Archived == nil:
			next.Archived, action = new(s.now()), "iam.projects.archive"
		case !archived && project.Archived != nil:
			next.Archived, action = nil, "iam.projects.restore"
		}
	}
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		if err := q.UpdateProject(ctx, next); err != nil {
			return err
		}
		if action != "iam.projects.update" {
			if err := q.RequestReattribution(ctx, viewer.Organization); err != nil {
				return err
			}
		}
		return record(ctx, q, audit{organization: viewer.Organization, actor: viewer, action: action, kind: "project", target: fmt.Sprint(project.ID), details: patchDetails(patch)})
	})
	if err != nil {
		return models.Project{}, fmt.Errorf("update the project %s: %w", in.Project, err)
	}
	return s.single(ctx, viewer, in.Project)
}

func (s *Services) SaveRules(ctx context.Context, viewer domain.Viewer, in models.RulesRequest) (models.Project, error) {
	current, _, err := s.editable(ctx, viewer, in.Project)
	if err != nil {
		return models.Project{}, err
	}
	added, err := ruleset(viewer.Organization, in.Body.Rules)
	if err != nil {
		return models.Project{}, err
	}
	added.Project = current.Project.ID
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		if _, err := q.ClearRules(ctx, schemas.ClearRulesParams{Organization: viewer.Organization, Project: current.Project.ID}); err != nil {
			return err
		}
		if err := q.AddRules(ctx, added); err != nil {
			return err
		}
		if err := q.RequestReattribution(ctx, viewer.Organization); err != nil {
			return err
		}
		return record(ctx, q, audit{organization: viewer.Organization, actor: viewer, action: "iam.projects.update", kind: "project", target: fmt.Sprint(current.Project.ID), details: in.Body})
	})
	if err != nil {
		return models.Project{}, fmt.Errorf("save the rules of %s: %w", in.Project, err)
	}
	return s.single(ctx, viewer, in.Project)
}

func ruleset(organization string, rules []models.Rule) (schemas.AddRulesParams, error) {
	added := schemas.AddRulesParams{Organization: organization, Priorities: []int32{}, Selectors: []string{}}
	for _, rule := range rules {
		if err := domain.CheckSelector(rule.Selector); err != nil {
			return added, err
		}
		added.Priorities = append(added.Priorities, rule.Priority)
		added.Selectors = append(added.Selectors, string(pack(rule.Selector)))
	}
	return added, nil
}

func (s *Services) editable(ctx context.Context, viewer domain.Viewer, slug string) (schemas.ProjectRow, domain.Tree, error) {
	if err := admitted(viewer); err != nil {
		return schemas.ProjectRow{}, domain.Tree{}, err
	}
	current, err := s.project(ctx, viewer.Organization, slug)
	if err != nil {
		return current, domain.Tree{}, err
	}
	if err := s.can(ctx, viewer, domain.ProjectsWrite, projectTarget(current)); err != nil {
		return current, domain.Tree{}, err
	}
	tree, err := s.tree(ctx, viewer.Organization)
	return current, tree, err
}

func (s *Services) single(ctx context.Context, viewer domain.Viewer, slug string) (models.Project, error) {
	current, err := s.project(ctx, viewer.Organization, slug)
	if err != nil {
		return models.Project{}, err
	}
	tree, err := s.tree(ctx, viewer.Organization)
	if err != nil {
		return models.Project{}, err
	}
	item := projectModel(current.Project, tree)
	rules, err := s.store.Rules(ctx, schemas.RulesParams{Organization: viewer.Organization, Project: &current.Project.ID})
	if err != nil {
		return item, fmt.Errorf("list the rules: %w", err)
	}
	for _, rule := range rules {
		item.Rules = append(item.Rules, ruleModel(rule))
	}
	spent, err := s.spending(ctx, viewer, tree, []schemas.ProjectsRow{{Project: current.Project, Path: current.Path}})
	if value, visible := spent[current.Project.ID]; visible {
		item.Spent = &value
	}
	return item, err
}

func owner(tree domain.Tree, path *string) (*int64, domain.Target, error) {
	if path == nil {
		return nil, domain.Target{}, nil
	}
	unit, found := tree.Find(*path)
	if !found {
		return nil, domain.Target{}, domain.Missing(fmt.Sprintf("Unit %s not found", *path))
	}
	return &unit.ID, domain.UnitTarget(&unit.Path), nil
}

func patchDetails(patch models.ProjectPatch) map[string]any {
	details := map[string]any{}
	if patch.Name != nil {
		details["name"] = *patch.Name
	}
	if patch.Kind != nil {
		details["kind"] = *patch.Kind
	}
	if patch.Unit.Sent {
		details["unit"] = patch.Unit.Pointer()
	}
	if patch.Budget.Sent {
		details["budget"] = patch.Budget.Pointer()
	}
	if patch.Status != nil {
		details["status"] = *patch.Status
	}
	return details
}

func projectModel(p schemas.Project, tree domain.Tree) models.Project {
	status := statusActive
	if p.Archived != nil {
		status = statusArchived
	}
	return models.Project{ID: p.ID, Slug: p.Slug, Name: p.Name, Kind: p.Kind, Unit: slugs(tree, p.Unit), Status: status, Archived: p.Archived, Budget: p.Budget, Rules: []models.Rule{}}
}

func ruleModel(row schemas.RulesRow) models.Rule {
	return models.Rule{Priority: row.Priority, Selector: unpack[map[string]string](row.Selector)}
}

var projectCatalog = catalog[models.Project]{
	key: func(p models.Project) string { return p.Slug },
	sorts: map[string]func(models.Project) any{
		"name":   func(p models.Project) any { return p.Name },
		"slug":   func(p models.Project) any { return p.Slug },
		"kind":   func(p models.Project) any { return p.Kind },
		"unit":   func(p models.Project) any { return p.Unit },
		"budget": func(p models.Project) any { return p.Budget },
		"spent":  func(p models.Project) any { return p.Spent },
	},
	filters: map[string]func(models.Project) []string{
		"unit":   func(p models.Project) []string { return present(p.Unit) },
		"status": func(p models.Project) []string { return one(p.Status) },
		"kind":   func(p models.Project) []string { return one(p.Kind) },
	},
	search: []func(models.Project) string{
		func(p models.Project) string { return p.Name },
		func(p models.Project) string { return p.Slug },
		func(p models.Project) string { return p.Kind },
	},
}
