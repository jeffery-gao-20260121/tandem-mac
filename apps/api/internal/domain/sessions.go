package domain

import (
	"context"
	"strings"
	"time"
)

const (
	SessionLifetime = 8 * time.Hour
	AttemptLifetime = 10 * time.Minute
	Administrator   = "admin"
)

type Viewer struct {
	Email        string
	Organization string
	Confined     bool
	Admin        bool
	Started      time.Time
}

type Attempt struct {
	State    string
	Nonce    string
	Verifier string
	Next     string
}

type Claims struct {
	Email    string `json:"email"`
	Verified any    `json:"email_verified"`
}

type Provider interface {
	Authorize(ctx context.Context, a Attempt) (string, error)
	Identify(ctx context.Context, a Attempt, code string) (Claims, error)
}

func (v Viewer) Label() string {
	if v.Admin {
		return Administrator
	}
	return v.Email
}

func (v Viewer) Impersonating() bool {
	return v.Admin && v.Email != ""
}

func (c Claims) Identity() (string, error) {
	email := strings.ToLower(strings.TrimSpace(c.Email))
	verified := true
	switch value := c.Verified.(type) {
	case bool:
		verified = value
	case string:
		verified = !strings.EqualFold(value, "false")
	}
	if !verified || !ValidEmail(email) {
		return "", ErrUnverified
	}
	return email, nil
}
