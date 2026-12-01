package audit

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mspbots/tandem/apps/api/internal/database"
)

type Store struct {
	queries *database.Queries
}

func New(db database.DBTX) *Store {
	return &Store{queries: database.New(db)}
}

func (s *Store) Record(ctx context.Context, actor, action, target string, detail map[string]any) error {
	encoded, err := json.Marshal(detail)
	if err != nil {
		return fmt.Errorf("encode %s detail: %w", action, err)
	}
	if err := s.queries.Record(ctx, database.RecordParams{Actor: actor, Action: action, Target: &target, Detail: encoded}); err != nil {
		return fmt.Errorf("record %s: %w", action, err)
	}
	return nil
}
