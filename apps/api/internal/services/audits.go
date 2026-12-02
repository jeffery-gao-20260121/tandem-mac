package services

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

func (s *Services) view(ctx context.Context, viewer, target string, detail map[string]any) error {
	encoded, err := json.Marshal(detail)
	if err != nil {
		return err
	}
	if err := s.store.Record(ctx, schemas.RecordParams{Actor: viewer, Action: "view", Target: &target, Detail: encoded}); err != nil {
		return fmt.Errorf("record the audit entry: %w", err)
	}
	return nil
}
