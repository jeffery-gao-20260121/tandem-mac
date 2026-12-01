package policies

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/mspbots/tandem/apps/api/internal/database"
)

type Store struct {
	queries *database.Queries
}

func New(db database.DBTX) *Store {
	return &Store{queries: database.New(db)}
}

func (s *Store) Enabled(ctx context.Context, namespace, key string) (bool, error) {
	value, err := s.queries.Policy(ctx, database.PolicyParams{Key: key, Namespace: namespace})
	if errors.Is(err, pgx.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("policy %s: %w", key, err)
	}
	var enabled bool
	if err := json.Unmarshal(value, &enabled); err != nil {
		return false, fmt.Errorf("policy %s is not a switch: %w", key, err)
	}
	return enabled, nil
}
