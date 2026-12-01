package tokens

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"regexp"
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/jackc/pgx/v5"

	"github.com/mspbots/tandem/apps/api/internal/database"
)

var (
	ErrInvalid = errors.New("invalid token")
	format     = regexp.MustCompile(`^tdm_[0-9A-Za-z]{40}$`)
)

type Holder struct {
	ID        string
	Email     string
	Namespace string
}

type Store struct {
	queries *database.Queries
	log     *slog.Logger
	cache   *expirable.LRU[string, Holder]
	seen    *expirable.LRU[string, struct{}]
}

func New(db database.DBTX, log *slog.Logger) *Store {
	return &Store{
		queries: database.New(db),
		log:     log,
		cache:   expirable.NewLRU[string, Holder](10_000, nil, time.Minute),
		seen:    expirable.NewLRU[string, struct{}](10_000, nil, time.Minute),
	}
}

func (s *Store) Verify(ctx context.Context, token, ip string) (Holder, error) {
	if !format.MatchString(token) {
		return Holder{}, ErrInvalid
	}
	sum := sha256.Sum256([]byte(token))
	key := hex.EncodeToString(sum[:])
	holder, ok := s.cache.Get(key)
	if !ok {
		row, err := s.queries.Holder(ctx, sum[:])
		if errors.Is(err, pgx.ErrNoRows) {
			return Holder{}, ErrInvalid
		}
		if err != nil {
			return Holder{}, fmt.Errorf("verify token: %w", err)
		}
		holder = Holder{ID: row.ID, Email: row.Email, Namespace: row.Namespace}
		s.cache.Add(key, holder)
	}
	s.touch(ctx, holder.ID, ip)
	return holder, nil
}

func (s *Store) touch(ctx context.Context, id, ip string) {
	if _, recent := s.seen.Get(id); recent {
		return
	}
	var address *netip.Addr
	if parsed, err := netip.ParseAddr(ip); err == nil {
		address = &parsed
	}
	if err := s.queries.Touch(ctx, database.TouchParams{ID: id, Ip: address}); err != nil {
		s.log.WarnContext(ctx, "token usage not recorded", "token", id, "error", err)
		return
	}
	s.seen.Add(id, struct{}{})
}
