package services

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"log/slog"
	"net/netip"
	"strings"
	"sync/atomic"
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

type Store interface {
	schemas.Querier
	Ping(ctx context.Context) error
	Transact(ctx context.Context, work func(schemas.Querier) error) error
	Exclusive(ctx context.Context, name string, work func(context.Context) error) (bool, error)
}

type Options struct {
	Store    Store
	Archive  domain.Archive
	Provider domain.Provider
	Password string
	Origin   string
	Device   string
	Version  string
	Log      *slog.Logger
}

type Services struct {
	store        Store
	archive      domain.Archive
	provider     domain.Provider
	password     [sha256.Size]byte
	origin       string
	verification string
	version      string
	log          *slog.Logger
	now          func() time.Time
	holders      *expirable.LRU[string, domain.Holder]
	callers      *expirable.LRU[string, domain.Key]
	touched      *expirable.LRU[string, struct{}]
	pricing      atomic.Pointer[domain.Pricing]
}

func New(o Options) *Services {
	return &Services{
		store:        o.Store,
		archive:      o.Archive,
		provider:     o.Provider,
		password:     sha256.Sum256([]byte(o.Password)),
		origin:       strings.TrimRight(o.Origin, "/"),
		verification: cmp.Or(o.Device, strings.TrimRight(o.Origin, "/")+"/device"),
		version:      o.Version,
		log:          o.Log,
		now:          time.Now,
		holders:      expirable.NewLRU[string, domain.Holder](10_000, nil, time.Minute),
		callers:      expirable.NewLRU[string, domain.Key](10_000, nil, time.Minute),
		touched:      expirable.NewLRU[string, struct{}](20_000, nil, time.Minute),
	}
}

func (s *Services) touch(ctx context.Context, id, ip string, update func(context.Context, *netip.Addr) error) {
	if _, recent := s.touched.Get(id); recent {
		return
	}
	var address *netip.Addr
	if parsed, err := netip.ParseAddr(ip); err == nil {
		address = &parsed
	}
	if err := update(ctx, address); err != nil {
		s.log.WarnContext(ctx, "usage not recorded", "id", id, "error", err)
		return
	}
	s.touched.Add(id, struct{}{})
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func plain(pointer *string) string {
	if pointer == nil {
		return ""
	}
	return *pointer
}

func unpack(raw []byte) any {
	var value any
	if len(raw) == 0 || json.Unmarshal(raw, &value) != nil {
		return nil
	}
	return value
}

func pack(value any) []byte {
	encoded, _ := json.Marshal(value)
	return encoded
}
