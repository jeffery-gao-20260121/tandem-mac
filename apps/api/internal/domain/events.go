package domain

import (
	"strconv"
	"strings"
	"time"
)

const (
	BatchLimit = 200
	eventAge   = 35 * 24 * time.Hour
	eventSkew  = 10 * time.Minute
)

func Admissible(moment, now time.Time) bool {
	return !moment.Before(now.Add(-eventAge)) && !moment.After(now.Add(eventSkew))
}

func TurnID(session string, turn int) string {
	return session + ":" + strconv.Itoa(turn)
}

func ValidSessionEvent(id, session, phase string) bool {
	stamp, found := strings.CutPrefix(id, session+":"+phase+":")
	return found && stamp != "" && strings.Trim(stamp, "0123456789") == ""
}
