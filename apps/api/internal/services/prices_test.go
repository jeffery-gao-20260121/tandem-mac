package services

import (
	"context"
	"log/slog"
	"slices"
	"testing"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

type archive struct{ domain.Archive }

func (archive) Models(context.Context) ([]domain.Model, error) {
	return []domain.Model{{Name: "claude-opus-5-5", Pattern: `(?i)^(anthropic/)?claude-opus-5-5$`, Scope: "LANGFUSE", Tiers: []domain.Tier{{Default: true, Prices: map[string]float64{
		"input": 4e-6, "output": 20e-6, "cache_read_input_tokens": 0.2e-6, "input_cache_creation_5m": 5e-6, "input_cache_creation_1h": 8e-6,
	}}}}}, nil
}

type store struct {
	Store
	held   bool
	usage  []schemas.Usage
	audits []schemas.RecordParams
}

func (s *store) Exclusive(ctx context.Context, _ string, work func(context.Context) error) (bool, error) {
	if s.held {
		return false, nil
	}
	return true, work(ctx)
}

func (s *store) UnpricedModels(context.Context) ([]string, error) {
	var names []string
	for _, row := range s.usage {
		if row.Cost == nil && !slices.Contains(names, row.Model) {
			names = append(names, row.Model)
		}
	}
	return names, nil
}

func (s *store) UnpricedUsage(_ context.Context, arg schemas.UnpricedUsageParams) ([]schemas.Usage, error) {
	var rows []schemas.Usage
	for _, row := range s.usage {
		if row.Cost == nil && slices.Contains(arg.Models, row.Model) && int64(len(rows)) < arg.Size {
			rows = append(rows, row)
		}
	}
	return rows, nil
}

func (s *store) SetCosts(_ context.Context, arg schemas.SetCostsParams) (int64, error) {
	var updated int64
	for i, model := range arg.Models {
		for j := range s.usage {
			row := &s.usage[j]
			if row.Organization == arg.Organizations[i] && row.Session == arg.Sessions[i] && row.Turn == arg.Turns[i] && row.Model == model {
				row.Cost = nil
				if arg.Costs[i] != -1 {
					row.Cost = &arg.Costs[i]
				}
				updated++
			}
		}
	}
	return updated, nil
}

func (s *store) Record(_ context.Context, arg schemas.RecordParams) error {
	s.audits = append(s.audits, arg)
	return nil
}

func unpriced() *store {
	stored := 1.5
	fake := &store{usage: []schemas.Usage{
		{Organization: "acme", Session: "priced", Turn: 1, Model: "claude-opus-5-5", Input: 1000, Cost: &stored},
		{Organization: "acme", Session: "unknown", Turn: 1, Model: "gpt-6-sol", Input: 1000},
	}}
	for turn := range int32(batch*2 + 1) {
		fake.usage = append(fake.usage, schemas.Usage{Organization: "acme", Session: "late", Turn: turn, Model: "claude-opus-5-5", Input: 1000, Output: 2000, CacheRead: 100_000, CacheWrite5m: 10_000, CacheWrite1h: 1000})
	}
	return fake
}

func charged(row schemas.Usage) float64 {
	if row.Cost == nil {
		return -1
	}
	return *row.Cost
}

func TestRefreshPricesSettles(t *testing.T) {
	fake := unpriced()
	s := New(Options{Store: fake, Archive: archive{}, Log: slog.New(slog.DiscardHandler)})
	if ran, err := s.RefreshPrices(t.Context()); !ran || err != nil {
		t.Fatalf("ran %v, %v", ran, err)
	}
	want := map[string]float64{"priced": 1.5, "unknown": -1, "late": 0.122}
	for _, row := range fake.usage {
		if got := charged(row); got != want[row.Session] {
			t.Fatalf("%s turn %d costs %v, want %v", row.Session, row.Turn, got, want[row.Session])
		}
	}
	if len(fake.audits) != 1 || fake.audits[0].Action != "system.tasks.run" || plain(fake.audits[0].TargetID) != "prices" || string(fake.audits[0].Details) != `{"updated":2001}` {
		t.Fatalf("audits %+v", fake.audits)
	}
	if ran, err := s.RefreshPrices(t.Context()); !ran || err != nil || len(fake.audits) != 1 {
		t.Errorf("refresh with nothing to settle: %v, %v, %d audits", ran, err, len(fake.audits))
	}
}

func TestRefreshPricesWhileAnotherProcessSettles(t *testing.T) {
	fake := unpriced()
	fake.held = true
	s := New(Options{Store: fake, Archive: archive{}, Log: slog.New(slog.DiscardHandler)})
	if ran, err := s.RefreshPrices(t.Context()); ran || err != nil {
		t.Fatalf("ran %v, %v", ran, err)
	}
	if _, ok := s.pricing.Load().Rates("claude-opus-5-5"); !ok {
		t.Error("the price table is not loaded")
	}
	if charged(fake.usage[len(fake.usage)-1]) != -1 || len(fake.audits) != 0 {
		t.Error("settled without the lock")
	}
}
