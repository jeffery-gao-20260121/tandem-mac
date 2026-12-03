package domain

import "time"

const (
	silenceWindow = 14
	silenceActive = 3
	silenceRecent = 3
)

func Day(moment time.Time, location *time.Location) time.Time {
	local := moment.In(location)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
}

func SilenceStart(now time.Time) time.Time {
	return now.AddDate(0, 0, -silenceWindow-2)
}

func Silent(days []time.Time, today time.Time) bool {
	active := make(map[time.Time]bool, len(days))
	for _, day := range days {
		active[Day(day, time.UTC)] = true
	}
	if active[today] {
		return false
	}
	quiet := 0
	for day := today.AddDate(0, 0, -1); quiet < silenceRecent; day = day.AddDate(0, 0, -1) {
		if !workday(day) {
			continue
		}
		if active[day] {
			return false
		}
		quiet++
	}
	worked := 0
	for day := today.AddDate(0, 0, -silenceWindow); day.Before(today); day = day.AddDate(0, 0, 1) {
		if workday(day) && active[day] {
			worked++
		}
	}
	return worked >= silenceActive
}

func workday(day time.Time) bool {
	return day.Weekday() != time.Saturday && day.Weekday() != time.Sunday
}
