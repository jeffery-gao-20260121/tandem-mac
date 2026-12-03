package services

import (
	"context"
	"fmt"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

func (s *Services) Reattribute(ctx context.Context) (bool, error) {
	return s.store.Exclusive(ctx, "attribution", func(ctx context.Context) error {
		organizations, err := s.store.Reattributions(ctx)
		if err != nil {
			return fmt.Errorf("list the organizations to reattribute: %w", err)
		}
		for _, organization := range organizations {
			err := s.store.Transact(ctx, func(q schemas.Querier) error {
				claimed, err := q.ClaimReattribution(ctx, organization)
				if err != nil || claimed == 0 {
					return err
				}
				updated, err := q.Reattribute(ctx, organization)
				if err != nil {
					return err
				}
				return record(ctx, q, audit{organization: organization, actor: domain.System{}, action: "iam.projects.reattribute", kind: "organization", target: organization,
					details: map[string]int64{"updated": updated}})
			})
			if err != nil {
				return fmt.Errorf("reattribute the turns of %s: %w", organization, err)
			}
		}
		return nil
	})
}
