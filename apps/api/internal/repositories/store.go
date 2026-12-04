package repositories

import (
	"context"
	"errors"
	"fmt"
	"hash/crc32"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

const duplicate = "23505"

type Store struct {
	*schemas.Queries
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{Queries: schemas.New(pool), pool: pool}
}

func (s *Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func (s *Store) Transact(ctx context.Context, work func(schemas.Querier) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return work(s.WithTx(tx))
	})
}

func (s *Store) Exclusive(ctx context.Context, name string, work func(context.Context) error) (bool, error) {
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return false, fmt.Errorf("reserve a database session for the lock %s: %w", name, err)
	}
	defer conn.Release()
	key := int64(crc32.ChecksumIEEE([]byte("tandem " + name)))
	q := schemas.New(conn)
	held, err := q.Lock(ctx, key)
	if err != nil || !held {
		return false, err
	}
	defer func() {
		if _, err := q.Unlock(context.WithoutCancel(ctx), key); err != nil {
			_ = conn.Conn().Close(context.WithoutCancel(ctx))
		}
	}()
	return true, work(ctx)
}

func Missing(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

func Duplicate(err error) bool {
	var failure *pgconn.PgError
	return errors.As(err, &failure) && failure.Code == duplicate
}
