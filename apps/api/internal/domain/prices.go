package domain

import (
	"cmp"
	"fmt"
	"math"
	"regexp"
	"slices"
	"time"
)

var scopes = []string{"PROJECT", "ORGANIZATION", "LANGFUSE"}

type Model struct {
	ID      string     `json:"id"`
	Name    string     `json:"modelName"`
	Pattern string     `json:"matchPattern"`
	Start   *time.Time `json:"startDate"`
	Scope   string     `json:"scope"`
	Created time.Time  `json:"createdAt"`
	Tiers   []Tier     `json:"pricingTiers"`
}

type Tier struct {
	Default bool               `json:"isDefault"`
	Prices  map[string]float64 `json:"prices"`
}

type Usage struct {
	Input        int64
	Output       int64
	CacheRead    int64
	CacheWrite5m int64
	CacheWrite1h int64
}

type Rates struct {
	Input        *float64
	Output       *float64
	CacheRead    *float64
	CacheWrite5m *float64
	CacheWrite1h *float64
}

type Pricing struct {
	models   []Model
	patterns []*regexp.Regexp
}

func NewPricing(models []Model) (*Pricing, []error) {
	sorted := slices.Clone(models)
	slices.SortStableFunc(sorted, precedence)
	pricing := &Pricing{}
	var skipped []error
	for _, model := range sorted {
		pattern, err := regexp.Compile(model.Pattern)
		if err != nil {
			skipped = append(skipped, fmt.Errorf("model %s with match pattern %q: %w", model.Name, model.Pattern, err))
			continue
		}
		pricing.models = append(pricing.models, model)
		pricing.patterns = append(pricing.patterns, pattern)
	}
	return pricing, skipped
}

func (p *Pricing) Match(name string) (Model, bool) {
	if p == nil {
		return Model{}, false
	}
	for i, pattern := range p.patterns {
		if pattern.MatchString(name) {
			return p.models[i], true
		}
	}
	return Model{}, false
}

func (p *Pricing) Rates(name string) (Rates, bool) {
	model, ok := p.Match(name)
	if !ok {
		return Rates{}, false
	}
	return model.Rates()
}

func (m Model) Rates() (Rates, bool) {
	i := slices.IndexFunc(m.Tiers, func(t Tier) bool { return t.Default })
	if i < 0 {
		return Rates{}, false
	}
	prices := m.Tiers[i].Prices
	price := func(keys ...string) *float64 {
		for _, key := range keys {
			if value, ok := prices[key]; ok {
				return &value
			}
		}
		return nil
	}
	return Rates{
		Input:        price("input"),
		Output:       price("output"),
		CacheRead:    price("cache_read_input_tokens", "input_cache_read"),
		CacheWrite5m: price("input_cache_creation_5m", "cache_creation_input_tokens", "input_cache_creation"),
		CacheWrite1h: price("input_cache_creation_1h", "cache_creation_input_tokens", "input_cache_creation"),
	}, true
}

func (r Rates) Cost(u Usage) float64 {
	total := 0.0
	for _, part := range []struct {
		rate   *float64
		tokens int64
	}{{r.Input, u.Input}, {r.Output, u.Output}, {r.CacheRead, u.CacheRead}, {r.CacheWrite5m, u.CacheWrite5m}, {r.CacheWrite1h, u.CacheWrite1h}} {
		if part.rate != nil {
			total += *part.rate * float64(part.tokens)
		}
	}
	return math.Round(total*1e6) / 1e6
}

func precedence(a, b Model) int {
	return cmp.Or(cmp.Compare(level(a.Scope), level(b.Scope)), later(a.Start, b.Start), b.Created.Compare(a.Created))
}

func level(scope string) int {
	if i := slices.Index(scopes, scope); i >= 0 {
		return i
	}
	return len(scopes)
}

func later(a, b *time.Time) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return 1
	case b == nil:
		return -1
	}
	return b.Compare(*a)
}
