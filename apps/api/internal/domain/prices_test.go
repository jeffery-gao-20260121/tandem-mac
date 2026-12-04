package domain

import (
	"testing"
	"time"
)

func priced(prices map[string]float64) []Tier {
	return []Tier{{Default: false, Prices: map[string]float64{"input": 1}}, {Default: true, Prices: prices}}
}

func moment(day string) *time.Time {
	parsed, _ := time.Parse(time.DateOnly, day)
	return &parsed
}

func TestMatchScope(t *testing.T) {
	pricing, skipped := NewPricing([]Model{
		{ID: "managed", Pattern: `(?i)^(anthropic/)?claude-opus-5-5$`, Scope: "LANGFUSE"},
		{ID: "organization", Pattern: `(?i)^claude-opus`, Scope: "ORGANIZATION"},
		{ID: "project", Pattern: `(?i)^claude-`, Scope: "PROJECT"},
	})
	if len(skipped) > 0 {
		t.Fatalf("skipped %v", skipped)
	}
	cases := map[string]string{"claude-opus-5-5": "project", "Claude-Opus-5-5": "project", "anthropic/claude-opus-5-5": "managed"}
	for name, want := range cases {
		if model, ok := pricing.Match(name); !ok || model.ID != want {
			t.Errorf("%s matched %q, %v", name, model.ID, ok)
		}
	}
	pricing, _ = NewPricing([]Model{
		{ID: "managed", Pattern: `^claude-opus-5-5$`, Scope: "LANGFUSE"},
		{ID: "organization", Pattern: `^claude-opus`, Scope: "ORGANIZATION"},
	})
	if model, _ := pricing.Match("claude-opus-5-5"); model.ID != "organization" {
		t.Errorf("matched %q instead of the organization model", model.ID)
	}
	if _, ok := pricing.Match("gpt-6-sol"); ok {
		t.Error("matched a model no pattern covers")
	}
}

func TestMatchStart(t *testing.T) {
	pricing, _ := NewPricing([]Model{
		{ID: "undated", Pattern: `^claude-opus-5-5$`, Scope: "PROJECT"},
		{ID: "old", Pattern: `^claude-opus-5-5$`, Scope: "PROJECT", Start: moment("2026-01-01")},
		{ID: "future", Pattern: `^claude-opus-5-5$`, Scope: "PROJECT", Start: moment("2099-01-01")},
		{ID: "managed", Pattern: `^claude-opus-5-5$`, Scope: "LANGFUSE", Start: moment("2100-01-01")},
	})
	if model, _ := pricing.Match("claude-opus-5-5"); model.ID != "future" {
		t.Errorf("matched %q instead of the latest start date of the project", model.ID)
	}
	pricing, _ = NewPricing([]Model{
		{ID: "undated", Pattern: `^claude-opus-5-5$`, Scope: "PROJECT"},
		{ID: "dated", Pattern: `^claude-opus-5-5$`, Scope: "PROJECT", Start: moment("2026-01-01")},
	})
	if model, _ := pricing.Match("claude-opus-5-5"); model.ID != "dated" {
		t.Errorf("matched %q, undated models come last", model.ID)
	}
	created := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	pricing, _ = NewPricing([]Model{
		{ID: "earlier", Pattern: `^claude-opus-5-5$`, Scope: "PROJECT", Created: created},
		{ID: "newer", Pattern: `^claude-opus-5-5$`, Scope: "PROJECT", Created: created.Add(time.Hour)},
	})
	if model, _ := pricing.Match("claude-opus-5-5"); model.ID != "newer" {
		t.Errorf("matched %q, the newer model breaks the tie", model.ID)
	}
}

func TestUnsupportedPattern(t *testing.T) {
	pricing, skipped := NewPricing([]Model{
		{ID: "lookahead", Name: "claude-any", Pattern: `^claude-(?!opus)`, Scope: "PROJECT"},
		{ID: "managed", Pattern: `(?i)^claude-sonnet-5-5$`, Scope: "LANGFUSE"},
	})
	if len(skipped) != 1 {
		t.Fatalf("skipped %v", skipped)
	}
	if model, ok := pricing.Match("claude-sonnet-5-5"); !ok || model.ID != "managed" {
		t.Errorf("matched %q, %v", model.ID, ok)
	}
}

func TestRates(t *testing.T) {
	split := Model{Tiers: priced(map[string]float64{
		"input": 4e-6, "output": 20e-6, "cache_read_input_tokens": 0.2e-6,
		"cache_creation_input_tokens": 5e-6, "input_cache_creation_5m": 5e-6, "input_cache_creation_1h": 8e-6,
	})}
	general := Model{Tiers: priced(map[string]float64{"input": 3e-6, "output": 15e-6, "input_cache_read": 0.3e-6, "cache_creation_input_tokens": 3.75e-6})}
	creation := Model{Tiers: priced(map[string]float64{"input": 2e-6, "input_cache_creation": 2.5e-6})}
	cases := []struct {
		name  string
		model Model
		want  [5]float64
	}{
		{"split", split, [5]float64{4e-6, 20e-6, 0.2e-6, 5e-6, 8e-6}},
		{"general cache write", general, [5]float64{3e-6, 15e-6, 0.3e-6, 3.75e-6, 3.75e-6}},
		{"input cache creation", creation, [5]float64{2e-6, -1, -1, 2.5e-6, 2.5e-6}},
	}
	for _, c := range cases {
		rates, ok := c.model.Rates()
		if !ok {
			t.Fatalf("%s: no default tier", c.name)
		}
		for i, rate := range []*float64{rates.Input, rates.Output, rates.CacheRead, rates.CacheWrite5m, rates.CacheWrite1h} {
			got := -1.0
			if rate != nil {
				got = *rate
			}
			if got != c.want[i] {
				t.Errorf("%s: rate %d is %v, want %v", c.name, i, got, c.want[i])
			}
		}
	}
	if _, ok := (Model{Tiers: []Tier{{Prices: map[string]float64{"input": 1}}}}).Rates(); ok {
		t.Error("a model without a default tier has rates")
	}
}

func TestCost(t *testing.T) {
	pricing, _ := NewPricing([]Model{
		{Pattern: `^claude-opus-5-5$`, Scope: "LANGFUSE", Tiers: priced(map[string]float64{
			"input": 4e-6, "output": 20e-6, "cache_read_input_tokens": 0.2e-6, "input_cache_creation_5m": 5e-6, "input_cache_creation_1h": 8e-6,
		})},
		{Pattern: `^gpt-3.5-turbo$`, Scope: "LANGFUSE"},
		{Pattern: `^claude-haiku-5-5$`, Scope: "LANGFUSE", Tiers: priced(map[string]float64{"input": 0.1e-6, "output": 0.5e-6})},
	})
	usage := Usage{Input: 1000, Output: 2000, CacheRead: 100_000, CacheWrite5m: 10_000, CacheWrite1h: 1000}
	rates, ok := pricing.Rates("claude-opus-5-5")
	if !ok || rates.Cost(usage) != 0.122 {
		t.Errorf("cost %v, %v", rates.Cost(usage), ok)
	}
	if rates, ok := pricing.Rates("claude-haiku-5-5"); !ok || rates.Cost(usage) != 0.0011 {
		t.Errorf("cost without cache prices %v, %v", rates.Cost(usage), ok)
	}
	if rates, _ := pricing.Rates("claude-opus-5-5"); rates.Cost(Usage{Input: 1}) != 0.000004 {
		t.Errorf("cost of one token %v", rates.Cost(Usage{Input: 1}))
	}
	if _, ok := pricing.Rates("gpt-3.5-turbo"); ok {
		t.Error("a match without a default tier is priced")
	}
	if _, ok := (*Pricing)(nil).Rates("claude-opus-5-5"); ok {
		t.Error("priced before the prices were loaded")
	}
}
