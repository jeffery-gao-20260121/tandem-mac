package domain

import (
	"crypto/sha256"
	"regexp"
)

var token = regexp.MustCompile(`^tdm_[0-9A-Za-z]{40}$`)

type Holder struct {
	ID        string
	Email     string
	Namespace string
}

func Digest(secret string) ([]byte, error) {
	if !token.MatchString(secret) {
		return nil, ErrInvalid
	}
	sum := sha256.Sum256([]byte(secret))
	return sum[:], nil
}
