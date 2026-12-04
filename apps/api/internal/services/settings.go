package services

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

var nodes = []string{domain.ScopeOrganization, domain.ScopeUnit, domain.ScopeProject}

type place struct {
	located
	chain []domain.Node
	tree  domain.Tree
}

func (s *Services) values(ctx context.Context, q schemas.Querier, organization string) ([]domain.Value, error) {
	rows, err := q.Settings(ctx, organization)
	if err != nil {
		return nil, fmt.Errorf("read the settings: %w", err)
	}
	values := make([]domain.Value, 0, len(rows))
	for _, row := range rows {
		values = append(values, domain.Value{Node: domain.Node{Type: row.NodeType, ID: row.NodeID}, Key: row.Key, Value: row.Value})
	}
	return values, nil
}

func (s *Services) effective(ctx context.Context, q schemas.Querier, organization string, chain []domain.Node) (map[string]domain.Resolved, error) {
	values, err := s.values(ctx, q, organization)
	if err != nil {
		return nil, err
	}
	return domain.Effective(values, chain), nil
}

func (s *Services) timezone(ctx context.Context, q schemas.Querier, organization string) (string, error) {
	resolved, err := s.effective(ctx, q, organization, domain.Chain(nil, ""))
	if err != nil {
		return "", err
	}
	var timezone string
	err = json.Unmarshal(resolved[domain.Catalog.Members.Timezone].Value, &timezone)
	return timezone, err
}

func decode[T any](resolved map[string]domain.Resolved) (T, error) {
	var result T
	values := make(map[string]json.RawMessage, len(resolved))
	for key, item := range resolved {
		values[key] = item.Value
	}
	if err := json.Unmarshal(pack(values), &result); err != nil {
		return result, fmt.Errorf("decode the settings: %w", err)
	}
	return result, nil
}

func (s *Services) Config(ctx context.Context, holder domain.Holder) (models.Config, error) {
	resolved, err := s.effective(ctx, s.store, holder.Organization, domain.Chain(nil, holder.Path))
	if err != nil {
		return models.Config{}, err
	}
	return decode[models.Config](resolved)
}

func (s *Services) MyConfig(ctx context.Context, viewer domain.Viewer) (models.Config, error) {
	if err := personal(viewer); err != nil {
		return models.Config{}, err
	}
	member, err := s.member(ctx, viewer.Organization, viewer.Member)
	if err != nil {
		return models.Config{}, err
	}
	resolved, err := s.effective(ctx, s.store, viewer.Organization, domain.Chain(nil, plain(member.Path)))
	if err != nil {
		return models.Config{}, err
	}
	return decode[models.Config](resolved)
}

func (s *Services) Uploading(ctx context.Context, holder domain.Holder) (bool, error) {
	resolved, err := s.effective(ctx, s.store, holder.Organization, domain.Chain(nil, holder.Path))
	if err != nil {
		return false, err
	}
	var enabled bool
	if err := json.Unmarshal(resolved[domain.ContentUpload].Value, &enabled); err != nil {
		return false, fmt.Errorf("%s is not a boolean: %w", domain.ContentUpload, err)
	}
	return enabled, nil
}

func (s *Services) node(ctx context.Context, organization, text string) (place, error) {
	reference, err := domain.ParseReference(text, nodes...)
	if err != nil {
		return place{}, err
	}
	tree, err := s.tree(ctx, organization)
	if err != nil {
		return place{}, err
	}
	at, err := s.locate(ctx, organization, tree, reference)
	if err != nil {
		return place{}, err
	}
	result := place{located: at, tree: tree, chain: domain.Chain(nil, "")}
	switch reference.Type {
	case domain.ScopeUnit:
		unit, _ := tree.Unit(*at.scope.ID)
		result.chain = domain.Chain(nil, unit.Path)
	case domain.ScopeProject:
		project, err := s.project(ctx, organization, reference.Value)
		if err != nil {
			return place{}, err
		}
		result.chain = domain.Chain(&project.Project.ID, plain(project.Path))
	}
	return result, nil
}

func (s *Services) Settings(ctx context.Context, viewer domain.Viewer, in models.NodeInput) ([]models.Setting, error) {
	if err := admitted(viewer); err != nil {
		return nil, err
	}
	at, err := s.node(ctx, viewer.Organization, in.Node)
	if err != nil {
		return nil, err
	}
	if err := s.can(ctx, viewer, domain.SettingsRead, at.target); err != nil {
		return nil, err
	}
	resolved, err := s.effective(ctx, s.store, viewer.Organization, at.chain)
	if err != nil {
		return nil, err
	}
	list := []models.Setting{}
	for _, setting := range domain.Catalog.Settings {
		if !setting.Settable(at.scope.Type) {
			continue
		}
		item := resolved[setting.Key]
		entry := models.Setting{Key: setting.Key, Value: unpack(item.Value)}
		if item.Source != nil {
			entry.Origin = new(where(at, *item.Source))
		}
		list = append(list, entry)
	}
	return list, nil
}

func where(at place, node domain.Node) string {
	switch node.Type {
	case domain.ScopeUnit:
		return domain.Reference{Type: domain.ScopeUnit, Value: at.tree.SlugPath(*node.ID)}.String()
	case domain.ScopeProject:
		return at.label
	}
	return domain.ScopeOrganization
}

func (s *Services) SetSetting(ctx context.Context, viewer domain.Viewer, in models.SettingRequest) (models.Setting, error) {
	at, setting, err := s.settable(ctx, viewer, in.SettingPath)
	if err != nil {
		return models.Setting{}, err
	}
	if err := setting.Check(in.Body.Value); err != nil {
		return models.Setting{}, err
	}
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		value := pack(in.Body.Value)
		if err := q.SetSetting(ctx, schemas.SetSettingParams{Organization: viewer.Organization, NodeType: at.scope.Type, NodeID: at.scope.ID, Key: in.Key, Value: value}); err != nil {
			return err
		}
		details := map[string]any{"node": at.label, "value": in.Body.Value}
		return record(ctx, q, audit{organization: viewer.Organization, actor: viewer, action: "iam.settings.update", kind: "setting", target: in.Key, details: details})
	})
	if err != nil {
		return models.Setting{}, fmt.Errorf("set %s on %s: %w", in.Key, at.label, err)
	}
	return models.Setting{Key: in.Key, Value: in.Body.Value, Origin: &at.label}, nil
}

func (s *Services) ResetSetting(ctx context.Context, viewer domain.Viewer, in models.SettingPath) error {
	at, _, err := s.settable(ctx, viewer, in)
	if err != nil {
		return err
	}
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		previous, err := q.ResetSetting(ctx, schemas.ResetSettingParams{Organization: viewer.Organization, NodeType: at.scope.Type, NodeID: at.scope.ID, Key: in.Key})
		if repositories.Missing(err) {
			return domain.Missing("The setting is not set on this node")
		}
		if err != nil {
			return err
		}
		details := map[string]any{"node": at.label, "previous": unpack(previous)}
		return record(ctx, q, audit{organization: viewer.Organization, actor: viewer, action: "iam.settings.reset", kind: "setting", target: in.Key, details: details})
	})
	if err != nil {
		return fmt.Errorf("reset %s on %s: %w", in.Key, at.label, err)
	}
	return nil
}

func (s *Services) settable(ctx context.Context, viewer domain.Viewer, in models.SettingPath) (place, domain.Setting, error) {
	if err := admitted(viewer); err != nil {
		return place{}, domain.Setting{}, err
	}
	at, err := s.node(ctx, viewer.Organization, in.Node)
	if err != nil {
		return place{}, domain.Setting{}, err
	}
	if err := s.can(ctx, viewer, domain.SettingsWrite, at.target); err != nil {
		return place{}, domain.Setting{}, err
	}
	setting, found := domain.Catalog.Setting(in.Key)
	if !found {
		return place{}, domain.Setting{}, domain.Missing(fmt.Sprintf("Setting %s not found", in.Key))
	}
	if !setting.Settable(at.scope.Type) {
		return place{}, domain.Setting{}, domain.Invalid(fmt.Sprintf("%s cannot be set on a %s", in.Key, at.scope.Type))
	}
	return at, setting, nil
}
