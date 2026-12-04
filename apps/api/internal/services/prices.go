package services

import (
	"context"
	"fmt"
	"time"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

func (s *Services) Prices(ctx context.Context, viewer domain.Viewer, in models.PricesInput) (models.Page[models.Price], error) {
	return priceCatalog.browse(ctx, s, browsing{viewer: viewer, input: in, action: "system.prices.export"}, func() ([]models.Price, error) {
		if err := operate(viewer); err != nil {
			return nil, err
		}
		rows, err := s.store.Prices(ctx)
		if err != nil {
			return nil, fmt.Errorf("list prices: %w", err)
		}
		list := make([]models.Price, 0, len(rows))
		for _, row := range rows {
			list = append(list, price(row))
		}
		return list, nil
	})
}

func (s *Services) SavePrice(ctx context.Context, viewer domain.Viewer, in models.PriceRequest) (models.Price, bool, error) {
	if err := operate(viewer); err != nil {
		return models.Price{}, false, err
	}
	key, err := priceKey(in.PricePath)
	if err != nil {
		return models.Price{}, false, err
	}
	var saved schemas.Price
	created := false
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		_, err := q.Price(ctx, key)
		switch {
		case repositories.Missing(err):
			created = true
		case err != nil:
			return err
		}
		rates := in.Body
		if err := q.SavePrice(ctx, schemas.SavePriceParams{
			Model:        key.Model,
			Effective:    key.Effective,
			Input:        rates.Input,
			Output:       rates.Output,
			CacheRead:    rates.CacheRead,
			CacheWrite5m: rates.CacheWrite5m,
			CacheWrite1h: rates.CacheWrite1h,
		}); err != nil {
			return err
		}
		if saved, err = q.Price(ctx, key); err != nil {
			return err
		}
		return record(ctx, q, audit{actor: viewer, action: "system.prices.update", kind: "price", target: key.Model, details: price(saved)})
	})
	if err != nil {
		return models.Price{}, false, fmt.Errorf("save the price: %w", err)
	}
	return price(saved), created, nil
}

func (s *Services) DeletePrice(ctx context.Context, viewer domain.Viewer, in models.PricePath) error {
	if err := operate(viewer); err != nil {
		return err
	}
	key, err := priceKey(in)
	if err != nil {
		return err
	}
	err = s.store.Transact(ctx, func(q schemas.Querier) error {
		deleted, err := q.DeletePrice(ctx, schemas.DeletePriceParams(key))
		if err != nil {
			return err
		}
		if deleted == 0 {
			return domain.Missing("Price not found")
		}
		return record(ctx, q, audit{actor: viewer, action: "system.prices.delete", kind: "price", target: key.Model, details: map[string]string{"effective": in.Effective}})
	})
	if err != nil {
		return fmt.Errorf("delete the price: %w", err)
	}
	return nil
}

func (s *Services) Unpriced(ctx context.Context, viewer domain.Viewer, in models.UnpricedInput) (models.Page[models.Unpriced], error) {
	return unpricedCatalog.browse(ctx, s, browsing{viewer: viewer, input: in, action: "system.prices.export"}, func() ([]models.Unpriced, error) {
		if err := operate(viewer); err != nil {
			return nil, err
		}
		rows, err := s.store.Unpriced(ctx)
		if err != nil {
			return nil, fmt.Errorf("list unpriced models: %w", err)
		}
		list := make([]models.Unpriced, 0, len(rows))
		for _, row := range rows {
			list = append(list, models.Unpriced{Model: row.Model, Turns: row.Turns, Seen: row.Seen})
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
	var result models.Recomputation
	err := s.store.Transact(ctx, func(q schemas.Querier) error {
		updated, err := q.Recompute(ctx, schemas.RecomputeParams{Since: from, Until: to.AddDate(0, 0, 1)})
		if err != nil {
			return err
		}
		result.Updated = updated
		return record(ctx, q, audit{actor: viewer, action: "system.prices.recompute", details: map[string]any{"from": in.From, "to": in.To, "updated": updated}})
	})
	if err != nil {
		return models.Recomputation{}, fmt.Errorf("recompute the costs: %w", err)
	}
	return result, nil
}

func priceKey(in models.PricePath) (schemas.PriceParams, error) {
	effective, err := time.Parse(time.DateOnly, in.Effective)
	if err != nil {
		return schemas.PriceParams{}, domain.Invalid("effective is not a date")
	}
	return schemas.PriceParams{Model: in.Model, Effective: effective}, nil
}

func price(row schemas.Price) models.Price {
	return models.Price{
		Model:     row.Model,
		Effective: row.Effective.Format(time.DateOnly),
		Rates: models.Rates{
			Input:        row.Input,
			Output:       row.Output,
			CacheRead:    row.CacheRead,
			CacheWrite5m: row.CacheWrite5m,
			CacheWrite1h: row.CacheWrite1h,
		},
	}
}

var priceCatalog = catalog[models.Price]{
	key: func(p models.Price) string { return p.Model + " " + p.Effective },
	sorts: map[string]func(models.Price) any{
		"model":     func(p models.Price) any { return p.Model },
		"effective": func(p models.Price) any { return p.Effective },
	},
	filters: map[string]func(models.Price) []string{
		"model": func(p models.Price) []string { return one(p.Model) },
	},
	search: []func(models.Price) string{
		func(p models.Price) string { return p.Model },
	},
}

var unpricedCatalog = catalog[models.Unpriced]{
	key: func(u models.Unpriced) string { return u.Model },
	sorts: map[string]func(models.Unpriced) any{
		"model":   func(u models.Unpriced) any { return u.Model },
		"turns":   func(u models.Unpriced) any { return u.Turns },
		"seen_at": func(u models.Unpriced) any { return u.Seen },
	},
	search: []func(models.Unpriced) string{
		func(u models.Unpriced) string { return u.Model },
	},
}
