package domain

import "time"

const ShareLimit = 64 << 10

func Monday(day time.Time) time.Time {
	return day.AddDate(0, 0, -(int(day.Weekday())+6)%7)
}
