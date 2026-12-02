package domain

import "errors"

var (
	ErrMissing   = errors.New("not found")
	ErrForbidden = errors.New("forbidden")
	ErrInvalid   = errors.New("invalid")
)
