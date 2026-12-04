package services

import (
	"context"
	"fmt"
	"time"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

type interval struct {
	timezone string
	location *time.Location
	now      time.Time
	period   domain.Period
}

func (s *Services) Platform(ctx context.Context, viewer domain.Viewer, in models.DaysInput) (models.Platform, error) {
	if err := operate(viewer); err != nil {
		return models.Platform{}, err
	}
	w, err := s.interval(standard(), in.Days)
	if err != nil {
		return models.Platform{}, err
	}
	counts, err := s.store.Platform(ctx)
	if err != nil {
		return models.Platform{}, fmt.Errorf("count organizations and members: %w", err)
	}
	current, err := s.consume(ctx, w.period.Window(w.location))
	if err != nil {
		return models.Platform{}, err
	}
	previous, err := s.consume(ctx, w.period.Prior(w.now, w.location))
	if err != nil {
		return models.Platform{}, err
	}
	daily, err := s.store.Consumption(ctx, w.period.Bounds(w.location, 1))
	if err != nil {
		return models.Platform{}, fmt.Errorf("sum the consumption by day: %w", err)
	}
	span := w.period.Window(w.location)
	mix, err := s.store.Mix(ctx, schemas.MixParams{Since: span[0], Until: span[1]})
	if err != nil {
		return models.Platform{}, fmt.Errorf("sum the consumption by model: %w", err)
	}
	result := models.Platform{
		Timezone:      w.timezone,
		Range:         w.span(),
		Organizations: models.Tally{Active: counts.ActiveOrganizations, Total: counts.Organizations},
		Members:       models.Tally{Active: counts.ActiveMembers, Total: counts.Members},
		Holders:       counts.Holders,
		Usage:         sum(current),
		Previous:      sum(previous),
		Days:          make([]models.Daily, w.period.Days),
		Models:        make([]models.Mix, 0, len(mix)),
	}
	for i, day := range w.period.Dates() {
		result.Days[i].Date = day.Format(time.DateOnly)
	}
	for _, row := range daily {
		day := &result.Days[row.Bin-1].Consumption
		day.Users += row.Users
		day.Turns += row.Turns
		day.Tokens += row.Tokens
		day.Cost += row.Cost
	}
	for _, row := range mix {
		result.Models = append(result.Models, models.Mix{Model: row.Model, Turns: row.Turns, Tokens: row.Tokens, Cost: row.Cost, Unpriced: row.Unpriced > 0})
		if row.Unpriced > 0 {
			result.Unpriced++
		}
	}
	return result, nil
}

func standard() string {
	setting, _ := domain.Catalog.Setting(domain.ReportTimezone)
	name, _ := setting.Default.(string)
	return name
}

func (s *Services) interval(name string, days int) (interval, error) {
	location, err := time.LoadLocation(name)
	if err != nil {
		return interval{}, fmt.Errorf("load %s %q: %w", domain.ReportTimezone, name, err)
	}
	now := s.now()
	today := domain.Day(now, location)
	return interval{timezone: name, location: location, now: now, period: domain.Period{First: today.AddDate(0, 0, 1-days), Days: days}}, nil
}

func (w interval) span() models.Span {
	return models.Span{From: w.period.First.Format(time.DateOnly), To: w.period.Last().Format(time.DateOnly), Elapsed: int64(w.period.Days)}
}

func (s *Services) consume(ctx context.Context, bounds []time.Time) (map[string]models.Consumption, error) {
	rows, err := s.store.Consumption(ctx, bounds)
	if err != nil {
		return nil, fmt.Errorf("sum the consumption: %w", err)
	}
	result := make(map[string]models.Consumption, len(rows))
	for _, row := range rows {
		result[row.Organization] = models.Consumption{Users: row.Users, Turns: row.Turns, Tokens: row.Tokens, Cost: row.Cost}
	}
	return result, nil
}

func sum(organizations map[string]models.Consumption) models.Consumption {
	var total models.Consumption
	for _, c := range organizations {
		total.Users += c.Users
		total.Turns += c.Turns
		total.Tokens += c.Tokens
		total.Cost += c.Cost
	}
	return total
}
