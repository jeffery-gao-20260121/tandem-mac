package services

import (
	"context"
	"fmt"
	"time"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

func (s *Services) DetectSilence(ctx context.Context) (bool, error) {
	return s.store.Exclusive(ctx, "silence", func(ctx context.Context) error {
		organizations, err := s.store.Organizations(ctx)
		if err != nil {
			return fmt.Errorf("list organizations: %w", err)
		}
		silent := 0
		for _, organization := range organizations {
			count, err := s.detect(ctx, organization.ID)
			if err != nil {
				return fmt.Errorf("detect silence in %s: %w", organization.ID, err)
			}
			silent += count
		}
		return s.finish(ctx, "silence", map[string]int{"organizations": len(organizations), "silent": silent})
	})
}

func (s *Services) detect(ctx context.Context, organization string) (int, error) {
	now := s.now()
	rows, err := s.store.Activity(ctx, schemas.ActivityParams{Organization: organization, Since: domain.SilenceStart(now)})
	if err != nil {
		return 0, err
	}
	exclusions, err := s.applicable(ctx, organization)
	if err != nil {
		return 0, err
	}
	members := []string{}
	for _, row := range rows {
		if exclusions.For(row.Email).Everything() {
			continue
		}
		location, err := time.LoadLocation(row.Timezone)
		if err != nil {
			return 0, fmt.Errorf("time zone of %s: %w", row.Member, err)
		}
		if domain.Silent(row.Days, domain.Day(now, location)) {
			members = append(members, row.Member)
		}
	}
	return len(members), s.store.Transact(ctx, func(q schemas.Querier) error {
		if err := q.ClearSilences(ctx, schemas.ClearSilencesParams{Organization: organization, Members: members}); err != nil {
			return err
		}
		for _, member := range members {
			if err := q.SaveSilence(ctx, schemas.SaveSilenceParams{Organization: organization, Member: member}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Services) Silences(ctx context.Context, viewer domain.Viewer, in models.SilencesInput) (models.Page[models.Silence], error) {
	return silenceCatalog.browse(ctx, s, browsing{viewer: viewer, input: in, action: "tandem.silences.export"}, func() ([]models.Silence, error) {
		coverage, err := s.scope(ctx, viewer, domain.SilencesRead)
		if err != nil {
			return nil, err
		}
		rows, err := s.store.Silences(ctx, schemas.SilencesParams{Organization: viewer.Organization, Whole: coverage.Whole, Paths: coverage.Paths(), Members: coverage.People()})
		if err != nil {
			return nil, fmt.Errorf("list silent members: %w", err)
		}
		tree, err := s.tree(ctx, viewer.Organization)
		if err != nil {
			return nil, err
		}
		list := make([]models.Silence, 0, len(rows))
		for _, row := range rows {
			list = append(list, models.Silence{Member: row.Member, Email: row.Email, Name: row.Name, Unit: slugs(tree, row.Unit), Detected: row.Detected, Seen: row.Seen})
		}
		return list, nil
	})
}

var silenceCatalog = catalog[models.Silence]{
	key: func(s models.Silence) string { return s.Member },
	sorts: map[string]func(models.Silence) any{
		"name":        func(s models.Silence) any { return s.Name },
		"seen_at":     func(s models.Silence) any { return s.Seen },
		"detected_at": func(s models.Silence) any { return s.Detected },
	},
	filters: map[string]func(models.Silence) []string{
		"unit": func(s models.Silence) []string { return ancestry(s.Unit) },
	},
	search: []func(models.Silence) string{
		func(s models.Silence) string { return s.Name },
		func(s models.Silence) string { return s.Email },
	},
}
