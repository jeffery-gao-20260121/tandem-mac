package services

import (
	"context"
	"fmt"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

func (s *Services) Cleanup(ctx context.Context) (bool, error) {
	return s.store.Exclusive(ctx, "cleanup", func(ctx context.Context) error {
		now := s.now()
		retained, lapsed := domain.Retained(now), domain.Lapsed(now)
		steps := []struct {
			table string
			purge func(context.Context) (int64, error)
		}{
			{"turns", func(ctx context.Context) (int64, error) { return s.store.PurgeTurns(ctx, retained) }},
			{"sessions", func(ctx context.Context) (int64, error) { return s.store.PurgeSessions(ctx, retained) }},
			{"session_events", s.store.PurgeSessionEvents},
			{"shares", func(ctx context.Context) (int64, error) { return s.store.PurgeShares(ctx, retained) }},
			{"audits", func(ctx context.Context) (int64, error) { return s.store.PurgeAudits(ctx, retained) }},
			{"devices", func(ctx context.Context) (int64, error) { return s.store.PurgeDevices(ctx, now) }},
			{"links", func(ctx context.Context) (int64, error) { return s.store.PurgeLinks(ctx, now) }},
			{"tokens", func(ctx context.Context) (int64, error) { return s.store.PurgeTokens(ctx, lapsed) }},
			{"keys", func(ctx context.Context) (int64, error) {
				return s.store.PurgeKeys(ctx, schemas.PurgeKeysParams{Before: lapsed, Now: now})
			}},
		}
		deleted := make(map[string]int64, len(steps))
		for _, step := range steps {
			count, err := step.purge(ctx)
			if err != nil {
				return fmt.Errorf("purge %s: %w", step.table, err)
			}
			deleted[step.table] = count
		}
		return s.finish(ctx, "cleanup", deleted)
	})
}

func (s *Services) finish(ctx context.Context, task string, detail any) error {
	return record(ctx, s.store, audit{actor: domain.System{}, action: "system.tasks.run", kind: "task", target: task, details: detail})
}
