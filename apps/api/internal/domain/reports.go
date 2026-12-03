package domain

import (
	"cmp"
	"slices"
	"time"
)

type Range string

const (
	RangeWeek     Range = "week"
	RangePrevious Range = "previous"
	RangeRecent   Range = "recent"
)

type Kind string

const (
	KindHeavy Kind = "heavy"
	KindLow   Kind = "low"
	KindIdle  Kind = "idle"
)

type Status string

const (
	StatusUnbound Status = "unbound"
	StatusSilent  Status = "silent"
	StatusNormal  Status = "normal"
	StatusStale   Status = "stale"
)

const (
	PageSize    = 50
	ExportLimit = 10_000
	TopLimit    = 10
	Favorites   = 3
	freshness   = 72 * time.Hour
	idleWindow  = 7 * 24 * time.Hour
	movingDays  = 7
	recentWeeks = 4
	trendWeeks  = 12
	yearWeeks   = 52
)

var (
	LengthBounds = []int64{1, 2, 4, 8, 16, 32, 64}
	TurnBounds   = []int64{0, 1, 5, 10, 20, 50, 100, 200, 500}
)

type Period struct {
	First time.Time
	Days  int
}

type Streaks struct {
	Current int
	Longest int
}

func (r Range) Period(today time.Time) Period {
	week := Monday(today)
	switch r {
	case RangePrevious:
		return Period{First: week.AddDate(0, 0, -7), Days: 7}
	case RangeRecent:
		return Period{First: week.AddDate(0, 0, -7*(recentWeeks-1)), Days: 7 * recentWeeks}
	}
	return Period{First: week, Days: 7}
}

func Year(today time.Time) Period {
	week := Monday(today)
	return Period{First: week.AddDate(0, 0, -7*(yearWeeks-1)), Days: 7 * yearWeeks}
}

func (p Period) Trend() Period {
	last := p.First.AddDate(0, 0, p.Days-7)
	return Period{First: last.AddDate(0, 0, -7*(trendWeeks-1)), Days: 7 * trendWeeks}
}

func (p Period) Lead() Period {
	return Period{First: p.First.AddDate(0, 0, 1-movingDays), Days: p.Days + movingDays - 1}
}

func (p Period) Last() time.Time {
	return p.First.AddDate(0, 0, p.Days-1)
}

func (p Period) Before() Period {
	return Period{First: p.First.AddDate(0, 0, -p.Days), Days: p.Days}
}

func (p Period) Dates() []time.Time {
	dates := make([]time.Time, p.Days)
	for i := range dates {
		dates[i] = p.First.AddDate(0, 0, i)
	}
	return dates
}

func (p Period) Since(location *time.Location) time.Time {
	return Midnight(p.First, location)
}

func (p Period) Until(location *time.Location) time.Time {
	return Midnight(p.First.AddDate(0, 0, p.Days), location)
}

func (p Period) End(now time.Time, location *time.Location) time.Time {
	if until := p.Until(location); until.Before(now) {
		return until
	}
	return now
}

func (p Period) Prior(now time.Time, location *time.Location) []time.Time {
	return []time.Time{p.Before().Since(location), p.End(now, location).In(location).AddDate(0, 0, -p.Days)}
}

func (p Period) Window(location *time.Location) []time.Time {
	return []time.Time{p.Since(location), p.Until(location)}
}

func (p Period) Bounds(location *time.Location, step int) []time.Time {
	bounds := make([]time.Time, 0, p.Days/step+1)
	for offset := 0; offset <= p.Days; offset += step {
		bounds = append(bounds, Midnight(p.First.AddDate(0, 0, offset), location))
	}
	return bounds
}

func Moving(turns map[time.Time]int64, day time.Time) float64 {
	var sum int64
	for offset := range movingDays {
		sum += turns[day.AddDate(0, 0, -offset)]
	}
	return float64(sum) / movingDays
}

func Bucket(value int64, bounds []int64) int {
	index, found := slices.BinarySearch(bounds, value)
	if found {
		return index
	}
	return index - 1
}

func Ratio(numerator, denominator float64) *float64 {
	if denominator == 0 {
		return nil
	}
	value := numerator / denominator
	return &value
}

func Valid(created time.Time, revoked *time.Time, moment time.Time) bool {
	return created.Before(moment) && (revoked == nil || !revoked.Before(moment))
}

func Midnight(day time.Time, location *time.Location) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, location)
}

func Elapsed(p Period, today time.Time) int {
	days := int(today.Sub(p.First).Hours()/24) + 1
	return max(0, min(days, p.Days))
}

func Busiest(turns map[time.Time]int64, p Period, today time.Time) (time.Time, int64) {
	var best time.Time
	var most int64
	for _, day := range p.Dates() {
		if day.After(today) {
			break
		}
		if turns[day] > most {
			best, most = day, turns[day]
		}
	}
	return best, most
}

func Streak(turns map[time.Time]int64, p Period, today time.Time) Streaks {
	var streaks Streaks
	run := 0
	for _, day := range p.Dates() {
		if day.After(today) {
			break
		}
		if turns[day] > 0 {
			run++
			streaks.Longest = max(streaks.Longest, run)
		} else {
			run = 0
		}
	}
	day := today
	if turns[day] == 0 {
		day = day.AddDate(0, 0, -1)
	}
	for ; !day.Before(p.First) && turns[day] > 0; day = day.AddDate(0, 0, -1) {
		streaks.Current++
	}
	return streaks
}

func Plugin(bound, silent, fresh bool) Status {
	switch {
	case !bound:
		return StatusUnbound
	case silent:
		return StatusSilent
	case fresh:
		return StatusNormal
	}
	return StatusStale
}

func Fresh(now time.Time) time.Time {
	return now.Add(-freshness)
}

func Idle(now time.Time) (time.Time, time.Time) {
	return now.Add(-idleWindow), now.Add(eventSkew)
}

func Heavy(turns []int64, ratio float64) func(int64) bool {
	sorted := slices.Clone(turns)
	slices.SortFunc(sorted, func(a, b int64) int { return cmp.Compare(b, a) })
	return func(count int64) bool {
		above, _ := slices.BinarySearchFunc(sorted, count, func(item, target int64) int { return cmp.Compare(target, item) })
		return above == 0 || float64(above)/float64(len(sorted)-1) < ratio
	}
}
