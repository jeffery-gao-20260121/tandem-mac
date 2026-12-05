package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

const batch = 1000

var errUnloaded = errors.New("the model prices of Langfuse are not loaded yet")

type quote struct {
	rates domain.Rates
	ok    bool
}

func (s *Services) RefreshPrices(ctx context.Context) (bool, error) {
	list, err := s.archive.Models(ctx)
	if err != nil {
		return true, fmt.Errorf("fetch the model prices of Langfuse: %w", err)
	}
	pricing, skipped := domain.NewPricing(list)
	for _, err := range skipped {
		s.log.WarnContext(ctx, "skipped a Langfuse model whose match pattern Go cannot compile", "error", err)
	}
	s.pricing.Store(pricing)
	return s.store.Exclusive(ctx, "prices", func(ctx context.Context) error {
		return s.settle(ctx, pricing)
	})
}

func (s *Services) settle(ctx context.Context, pricing *domain.Pricing) error {
	names, err := s.store.UnpricedModels(ctx)
	if err != nil {
		return fmt.Errorf("list the models of usage without a cost: %w", err)
	}
	names = slices.DeleteFunc(names, func(name string) bool {
		_, ok := pricing.Rates(name)
		return !ok
	})
	var updated int64
	for more := len(names) > 0; more; {
		rows, err := s.store.UnpricedUsage(ctx, schemas.UnpricedUsageParams{Models: names, Size: batch})
		if err != nil {
			return fmt.Errorf("list the usage without a cost: %w", err)
		}
		count, err := s.store.SetCosts(ctx, costs(rows, pricing))
		if err != nil {
			return fmt.Errorf("set the costs: %w", err)
		}
		updated += count
		more = len(rows) == batch && count > 0
	}
	if updated == 0 {
		return nil
	}
	return s.finish(ctx, "prices", map[string]int64{"updated": updated})
}

func (s *Services) Prices(ctx context.Context, viewer domain.Viewer, in models.PricesInput) (models.Page[models.Price], error) {
	return priceCatalog.browse(ctx, s, browsing{viewer: viewer, input: in, action: "system.prices.export"}, func() ([]models.Price, error) {
		if err := operate(viewer); err != nil {
			return nil, err
		}
		pricing := s.pricing.Load()
		if pricing == nil {
			return nil, errUnloaded
		}
		rows, err := s.store.ModelUsage(ctx)
		if err != nil {
			return nil, fmt.Errorf("list the models in use: %w", err)
		}
		list := make([]models.Price, 0, len(rows))
		for _, row := range rows {
			price := models.Price{Model: row.Model, Turns: row.Turns, Unpriced: row.Unpriced, Seen: row.Seen}
			if model, ok := pricing.Match(row.Model); ok {
				price.Langfuse, price.Pattern, price.Scope, price.Start = model.Name, model.Pattern, strings.ToLower(model.Scope), model.Start
				if rates, ok := model.Rates(); ok {
					price.Priced = true
					price.Rates = models.Rates{
						Input:        million(rates.Input),
						Output:       million(rates.Output),
						CacheRead:    million(rates.CacheRead),
						CacheWrite5m: million(rates.CacheWrite5m),
						CacheWrite1h: million(rates.CacheWrite1h),
					}
				}
			}
			list = append(list, price)
		}
		return list, nil
	})
}

func (s *Services) Recompute(ctx context.Context, viewer domain.Viewer, in models.Period) (models.Recomputation, error) {
	if err := operate(viewer); err != nil {
		return models.Recomputation{}, err
	}
	from, fromErr := time.Parse(time.DateOnly, in.From)
	to, toErr := time.Parse(time.DateOnly, in.To)
	if fromErr != nil || toErr != nil || to.Before(from) {
		return models.Recomputation{}, domain.Invalid("from and to must be dates, and to cannot be before from")
	}
	pricing := s.pricing.Load()
	if pricing == nil {
		return models.Recomputation{}, errUnloaded
	}
	var result models.Recomputation
	err := s.store.Transact(ctx, func(q schemas.Querier) error {
		for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
			rows, err := q.Costs(ctx, schemas.CostsParams{Since: day, Until: day.AddDate(0, 0, 1)})
			if err != nil {
				return err
			}
			if len(rows) == 0 {
				continue
			}
			updated, err := q.SetCosts(ctx, costs(rows, pricing))
			if err != nil {
				return err
			}
			result.Updated += updated
		}
		return record(ctx, q, audit{actor: viewer, action: "system.prices.recompute", details: map[string]any{"from": in.From, "to": in.To, "updated": result.Updated}})
	})
	if err != nil {
		return models.Recomputation{}, fmt.Errorf("recompute the costs: %w", err)
	}
	return result, nil
}

func costs(rows []schemas.Usage, pricing *domain.Pricing) schemas.SetCostsParams {
	quotes := map[string]quote{}
	var update schemas.SetCostsParams
	for _, row := range rows {
		quoted, seen := quotes[row.Model]
		if !seen {
			quoted.rates, quoted.ok = pricing.Rates(row.Model)
			quotes[row.Model] = quoted
		}
		cost := -1.0
		if quoted.ok {
			cost = quoted.rates.Cost(domain.Usage{Input: row.Input, Output: row.Output, CacheRead: row.CacheRead, CacheWrite5m: row.CacheWrite5m, CacheWrite1h: row.CacheWrite1h})
		}
		update.Organizations = append(update.Organizations, row.Organization)
		update.Sessions = append(update.Sessions, row.Session)
		update.Turns = append(update.Turns, row.Turn)
		update.Models = append(update.Models, row.Model)
		update.Costs = append(update.Costs, cost)
	}
	return update
}

func million(rate *float64) *float64 {
	if rate == nil {
		return nil
	}
	value := math.Round(*rate*1e12) / 1e6
	return &value
}

var priceCatalog = catalog[models.Price]{
	key: func(p models.Price) string { return p.Model },
	sorts: map[string]func(models.Price) any{
		"model":   func(p models.Price) any { return p.Model },
		"turns":   func(p models.Price) any { return p.Turns },
		"seen_at": func(p models.Price) any { return p.Seen },
	},
	filters: map[string]func(models.Price) []string{
		"priced": func(p models.Price) []string { return one(strconv.FormatBool(p.Priced)) },
	},
	search: []func(models.Price) string{
		func(p models.Price) string { return p.Model },
		func(p models.Price) string { return p.Langfuse },
	},
}
