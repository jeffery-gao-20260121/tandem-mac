package domain

import "time"

const (
	LinkLength   = 32
	LinkLifetime = 60 * time.Second
)

func IsLink(token string) bool {
	return len(token) == LinkLength && base62(token)
}
