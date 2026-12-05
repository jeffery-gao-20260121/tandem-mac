package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

type index map[string]domain.Unit

func newIndex(tree domain.Tree) index {
	units := index{}
	for _, unit := range tree.Units() {
		units[tree.SlugPath(unit.ID)] = unit
	}
	return units
}

func (units index) missing(path string) (*domain.Unit, []string) {
	segments := strings.Split(path, "/")
	for i := len(segments); i > 0; i-- {
		if unit, found := units[strings.Join(segments[:i], "/")]; found {
			return &unit, segments[i:]
		}
	}
	return nil, segments
}

func (s *Services) ensure(ctx context.Context, q schemas.Querier, actor domain.Actor, units index, path string) (domain.Unit, error) {
	parent, absent := units.missing(path)
	if len(absent) == 0 {
		return *parent, nil
	}
	target := domain.Target{}
	if parent != nil {
		target = domain.UnitTarget(&parent.Path)
	}
	if err := s.can(ctx, actor, domain.UnitsWrite, target); err != nil {
		return domain.Unit{}, err
	}
	organization := tenant(actor)
	for _, slug := range absent {
		unit, err := s.create(ctx, q, actor, placement{organization: organization, parent: parent, slug: slug, name: slug})
		if err != nil {
			return domain.Unit{}, err
		}
		prefix := ""
		if parent != nil {
			prefix = units.path(*parent) + "/"
		}
		units[prefix+slug] = unit
		parent = &unit
	}
	return *parent, nil
}

func (units index) path(unit domain.Unit) string {
	for path, candidate := range units {
		if candidate.ID == unit.ID {
			return path
		}
	}
	return ""
}

type placement struct {
	organization string
	parent       *domain.Unit
	slug         string
	name         string
	kind         string
}

func (s *Services) create(ctx context.Context, q schemas.Querier, actor domain.Actor, p placement) (domain.Unit, error) {
	created := schemas.CreateUnitParams{Organization: p.organization, Slug: p.slug, Name: p.name, Kind: p.kind}
	path := ""
	if p.parent != nil {
		created.Parent, path = &p.parent.ID, p.parent.Path+"."
	}
	id, err := q.CreateUnit(ctx, created)
	if repositories.Duplicate(err) {
		return domain.Unit{}, domain.Conflict(fmt.Sprintf("A unit with the slug %s already exists there", p.slug))
	}
	if err != nil {
		return domain.Unit{}, err
	}
	unit := domain.Unit{ID: id, Parent: created.Parent, Slug: p.slug, Name: p.name, Kind: p.kind, Path: path + fmt.Sprint(id)}
	details := map[string]any{"slug": p.slug, "name": p.name, "kind": p.kind, "parent": created.Parent}
	return unit, record(ctx, q, audit{organization: p.organization, actor: actor, action: "iam.units.create", kind: "unit", target: fmt.Sprint(id), details: details})
}

func (s *Services) Units(ctx context.Context, viewer domain.Viewer) ([]models.Unit, error) {
	coverage, err := s.scope(ctx, viewer, domain.UnitsRead)
	if err != nil {
		return nil, err
	}
	return s.units(ctx, viewer.Organization, func(unit domain.Unit) bool { return coverage.Unit(unit.Path) })
}

func (s *Services) units(ctx context.Context, organization string, visible func(domain.Unit) bool) ([]models.Unit, error) {
	tree, err := s.tree(ctx, organization)
	if err != nil {
		return nil, err
	}
	counts, err := s.store.UnitCounts(ctx, organization)
	if err != nil {
		return nil, fmt.Errorf("count the members and bindings of the units: %w", err)
	}
	values, err := s.values(ctx, s.store, organization)
	if err != nil {
		return nil, err
	}
	list := []models.Unit{}
	for _, unit := range tree.Units() {
		if !visible(unit) {
			continue
		}
		item := unitModel(tree, unit)
		for _, count := range counts {
			if count.ID == unit.ID {
				item.Members, item.Bindings = count.Members, count.Bindings
			}
		}
		for _, value := range values {
			if value.Node.Type == domain.ScopeUnit && *value.Node.ID == unit.ID {
				item.Settings[value.Key] = unpack[any](value.Value)
			}
		}
		list = append(list, item)
	}
	return list, nil
}

func (s *Services) CreateUnit(ctx context.Context, viewer domain.Viewer, in models.UnitInput) (models.Unit, error) {
	if err := admitted(viewer); err != nil {
		return models.Unit{}, err
	}
	tree, err := s.tree(ctx, viewer.Organization)
	if err != nil {
		return models.Unit{}, err
	}
	var parent *domain.Unit
	target := domain.Target{}
	if in.Parent != "" {
		found, ok := tree.Find(in.Parent)
		if !ok {
			return models.Unit{}, domain.Missing(fmt.Sprintf("Unit %s not found", in.Parent))
		}
		parent, target = &found, domain.UnitTarget(&found.Path)
	}
	if err := s.can(ctx, viewer, domain.UnitsWrite, target); err != nil {
		return models.Unit{}, err
	}
	var unit domain.Unit
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		unit, err = s.create(ctx, q, viewer, placement{organization: viewer.Organization, parent: parent, slug: in.Slug, name: strings.TrimSpace(in.Name), kind: strings.TrimSpace(in.Kind)})
		return err
	})
	if err != nil {
		return models.Unit{}, fmt.Errorf("create the unit %s: %w", in.Slug, err)
	}
	return s.unit(ctx, viewer.Organization, unit.ID)
}

func (s *Services) UpdateUnit(ctx context.Context, viewer domain.Viewer, in models.UnitUpdate) (models.Unit, error) {
	tree, unit, err := s.writable(ctx, viewer, in.Unit)
	if err != nil {
		return models.Unit{}, err
	}
	patch := in.Body
	next := schemas.UpdateUnitParams{Organization: viewer.Organization, ID: unit.ID, Parent: unit.Parent, Slug: unit.Slug, Name: unit.Name, Kind: unit.Kind}
	if patch.Slug != nil {
		next.Slug = *patch.Slug
	}
	if patch.Name != nil {
		next.Name = strings.TrimSpace(*patch.Name)
	}
	if patch.Kind != nil {
		next.Kind = strings.TrimSpace(*patch.Kind)
	}
	target := ""
	if patch.Parent.Sent {
		next.Parent = nil
		destination := domain.Target{}
		if !patch.Parent.Null {
			parent, found := tree.Find(patch.Parent.Value)
			if !found {
				return models.Unit{}, domain.Missing(fmt.Sprintf("Unit %s not found", patch.Parent.Value))
			}
			if domain.Within(parent.Path, unit.Path) {
				return models.Unit{}, domain.Invalid("A unit cannot move under itself or its descendants")
			}
			next.Parent, target, destination = &parent.ID, parent.Path, domain.UnitTarget(&parent.Path)
		}
		if err := s.can(ctx, viewer, domain.UnitsWrite, destination); err != nil {
			return models.Unit{}, err
		}
	}
	moved := !same(next.Parent, unit.Parent)
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		if err := q.UpdateUnit(ctx, next); repositories.Duplicate(err) {
			return domain.Conflict(fmt.Sprintf("A unit with the slug %s already exists there", next.Slug))
		} else if err != nil {
			return err
		}
		action := "iam.units.update"
		details := map[string]any{"slug": next.Slug, "name": next.Name, "kind": next.Kind}
		if moved {
			if _, err := q.Reroot(ctx, schemas.RerootParams{Organization: viewer.Organization, Source: unit.Path, Target: target}); err != nil {
				return err
			}
			action, details["from"], details["to"] = "iam.units.move", unit.Parent, next.Parent
		}
		return record(ctx, q, audit{organization: viewer.Organization, actor: viewer, action: action, kind: "unit", target: fmt.Sprint(unit.ID), details: details})
	})
	if err != nil {
		return models.Unit{}, fmt.Errorf("update the unit %s: %w", in.Unit, err)
	}
	return s.unit(ctx, viewer.Organization, unit.ID)
}

func (s *Services) DeleteUnit(ctx context.Context, viewer domain.Viewer, in models.UnitPath) error {
	_, unit, err := s.writable(ctx, viewer, in.Unit)
	if err != nil {
		return err
	}
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		occupancy, err := q.Occupancy(ctx, schemas.OccupancyParams{Organization: viewer.Organization, ID: unit.ID})
		if err != nil {
			return err
		}
		switch {
		case occupancy.Members:
			return domain.Conflict("The unit still has members; move them first")
		case occupancy.Children:
			return domain.Conflict("The unit still has child units; delete or move them first")
		}
		bindings, err := q.DeleteScopeBindings(ctx, schemas.DeleteScopeBindingsParams{Organization: viewer.Organization, ScopeType: domain.ScopeUnit, ScopeID: &unit.ID})
		if err != nil {
			return err
		}
		settings, err := q.DeleteNodeSettings(ctx, schemas.DeleteNodeSettingsParams{Organization: viewer.Organization, NodeType: domain.ScopeUnit, NodeID: &unit.ID})
		if err != nil {
			return err
		}
		if _, err := q.DeleteUnit(ctx, schemas.DeleteUnitParams{Organization: viewer.Organization, ID: unit.ID}); err != nil {
			return err
		}
		details := map[string]any{"path": in.Unit, "bindings": bindings, "settings": settings}
		return record(ctx, q, audit{organization: viewer.Organization, actor: viewer, action: "iam.units.delete", kind: "unit", target: fmt.Sprint(unit.ID), details: details})
	})
	if err != nil {
		return fmt.Errorf("delete the unit %s: %w", in.Unit, err)
	}
	return nil
}

func (s *Services) writable(ctx context.Context, viewer domain.Viewer, path string) (domain.Tree, domain.Unit, error) {
	if err := admitted(viewer); err != nil {
		return domain.Tree{}, domain.Unit{}, err
	}
	tree, err := s.tree(ctx, viewer.Organization)
	if err != nil {
		return tree, domain.Unit{}, err
	}
	unit, found := tree.Find(path)
	if !found {
		return tree, unit, domain.Missing(fmt.Sprintf("Unit %s not found", path))
	}
	return tree, unit, s.can(ctx, viewer, domain.UnitsWrite, domain.UnitTarget(&unit.Path))
}

func (s *Services) unit(ctx context.Context, organization string, id int64) (models.Unit, error) {
	list, err := s.units(ctx, organization, func(unit domain.Unit) bool { return unit.ID == id })
	if err != nil || len(list) == 0 {
		return models.Unit{}, err
	}
	return list[0], nil
}

func unitModel(tree domain.Tree, unit domain.Unit) models.Unit {
	return models.Unit{ID: unit.ID, Path: tree.SlugPath(unit.ID), Parent: slugs(tree, unit.Parent), Slug: unit.Slug, Name: unit.Name, Kind: unit.Kind, Settings: map[string]any{}}
}
