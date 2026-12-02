package domain

import "context"

type Attempt struct {
	State    string
	Nonce    string
	Verifier string
	Next     string
}

type Provider interface {
	Begin(next string) (Attempt, string)
	Identify(ctx context.Context, code string, a Attempt) (string, error)
}
