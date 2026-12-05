package services

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

func (s *Services) Exclusions(ctx context.Context, viewer domain.Viewer, in models.ExclusionsInput) (models.Page[models.Exclusion], error) {
	return exclusionCatalog.browse(ctx, s, browsing{viewer: viewer, input: in, action: "system.exclusions.export"}, func() ([]models.Exclusion, error) {
		if err := operate(viewer); err != nil {
			return nil, err
		}
		rows, err := s.store.Exclusions(ctx)
		if err != nil {
			return nil, fmt.Errorf("list the exclusions: %w", err)
		}
		list := make([]models.Exclusion, 0, len(rows))
		for _, row := range rows {
			list = append(list, models.Exclusion{ID: row.ID, Organization: row.Organization, OrganizationName: row.OrganizationName, Selector: unpack[map[string]string](row.Selector), Created: row.Created})
		}
		return list, nil
	})
}

func (s *Services) CreateExclusion(ctx context.Context, viewer domain.Viewer, in models.ExclusionInput) (models.Exclusion, error) {
	if err := operate(viewer); err != nil {
		return models.Exclusion{}, err
	}
	if err := domain.CheckExclusion(in.Selector); err != nil {
		return models.Exclusion{}, err
	}
	result := models.Exclusion{Organization: in.Organization, Selector: in.Selector}
	err := s.store.Transact(ctx, func(q schemas.Querier) error {
		if in.Organization != nil {
			organization, err := q.Organization(ctx, *in.Organization)
			if repositories.Missing(err) {
				return domain.Missing("Organization not found")
			}
			if err != nil {
				return err
			}
			result.OrganizationName = &organization.Name
		}
		row, err := q.CreateExclusion(ctx, schemas.CreateExclusionParams{Organization: in.Organization, Selector: pack(in.Selector)})
		if err != nil {
			return err
		}
		result.ID, result.Created = row.ID, row.Created
		return record(ctx, q, audit{organization: plain(in.Organization), actor: viewer, action: "system.exclusions.create", kind: "exclusion", target: strconv.FormatInt(row.ID, 10), details: in})
	})
	if err != nil {
		return models.Exclusion{}, fmt.Errorf("create the exclusion: %w", err)
	}
	return result, nil
}

func (s *Services) DeleteExclusion(ctx context.Context, viewer domain.Viewer, in models.ExclusionPath) error {
	if err := operate(viewer); err != nil {
		return err
	}
	err := s.store.Transact(ctx, func(q schemas.Querier) error {
		row, err := q.DeleteExclusion(ctx, in.ID)
		if repositories.Missing(err) {
			return domain.Missing("Exclusion not found")
		}
		if err != nil {
			return err
		}
		details := models.ExclusionInput{Organization: row.Organization, Selector: unpack[map[string]string](row.Selector)}
		return record(ctx, q, audit{organization: plain(row.Organization), actor: viewer, action: "system.exclusions.delete", kind: "exclusion", target: strconv.FormatInt(in.ID, 10), details: details})
	})
	if err != nil {
		return fmt.Errorf("delete the exclusion: %w", err)
	}
	return nil
}

func (s *Services) Excluding(ctx context.Context, holder domain.Holder) (domain.Exclusions, error) {
	exclusions, err := s.applicable(ctx, holder.Organization)
	if err != nil {
		return nil, err
	}
	return exclusions.For(holder.Email), nil
}

func (s *Services) Withheld(ctx context.Context, holder domain.Holder, exclusions domain.Exclusions, sessions []string) ([]string, error) {
	if len(exclusions) == 0 || len(sessions) == 0 {
		return nil, nil
	}
	rows, err := s.store.SessionLabels(ctx, schemas.SessionLabelsParams{Organization: holder.Organization, Member: holder.Member, Sessions: sessions})
	if err != nil {
		return nil, fmt.Errorf("read the labels of the sessions: %w", err)
	}
	allowed := map[string]bool{}
	for _, row := range rows {
		allowed[row.ID] = !exclusions.Match(unpack[map[string]string](row.Labels))
	}
	var withheld []string
	for _, session := range sessions {
		if !allowed[session] {
			withheld = append(withheld, session)
		}
	}
	return withheld, nil
}

func (s *Services) applicable(ctx context.Context, organization string) (domain.Exclusions, error) {
	rows, err := s.store.ApplicableExclusions(ctx, organization)
	if err != nil {
		return nil, fmt.Errorf("list the exclusions: %w", err)
	}
	exclusions := make(domain.Exclusions, 0, len(rows))
	for _, row := range rows {
		if selector := unpack[map[string]string](row); len(selector) > 0 {
			exclusions = append(exclusions, selector)
		}
	}
	return exclusions, nil
}

var exclusionCatalog = catalog[models.Exclusion]{
	key: func(e models.Exclusion) string { return strconv.FormatInt(e.ID, 10) },
	sorts: map[string]func(models.Exclusion) any{
		"created_at": func(e models.Exclusion) any { return e.Created },
	},
	search: []func(models.Exclusion) string{
		func(e models.Exclusion) string { return plain(e.OrganizationName) },
		func(e models.Exclusion) string { return strings.Join(slices.Sorted(maps.Values(e.Selector)), " ") },
	},
}
