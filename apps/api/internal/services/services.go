package services

import (
	"context"
	"log/slog"
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

type Options struct {
	Store    schemas.Querier
	Source   domain.Source
	Provider domain.Provider
	Ping     func(context.Context) error
	Version  string
	Log      *slog.Logger
}

type Services struct {
	store    schemas.Querier
	source   domain.Source
	provider domain.Provider
	ping     func(context.Context) error
	version  string
	log      *slog.Logger
	now      func() time.Time
	holders  *expirable.LRU[string, domain.Holder]
	seen     *expirable.LRU[string, struct{}]
}

func New(o Options) *Services {
	return &Services{
		store:    o.Store,
		source:   o.Source,
		provider: o.Provider,
		ping:     o.Ping,
		version:  o.Version,
		log:      o.Log,
		now:      time.Now,
		holders:  expirable.NewLRU[string, domain.Holder](10_000, nil, time.Minute),
		seen:     expirable.NewLRU[string, struct{}](10_000, nil, time.Minute),
	}
}
