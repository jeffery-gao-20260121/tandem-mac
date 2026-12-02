package repositories

import (
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

type Store struct {
	*schemas.Queries
}

func New(db schemas.DBTX) *Store {
	return &Store{Queries: schemas.New(db)}
}

func Missing(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}
