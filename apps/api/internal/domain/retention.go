package domain

import "time"

func Retained(now time.Time) time.Time {
	return now.AddDate(-2, 0, 0)
}

func Lapsed(now time.Time) time.Time {
	return now.AddDate(-1, 0, 0)
}
