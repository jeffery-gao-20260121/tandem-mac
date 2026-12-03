package models

import "time"

type Code struct {
	Code    string    `json:"code" doc:"Install code for /tandem-login" example:"K7QX-2M9P"`
	Expires time.Time `json:"expires_at" doc:"The code works once and expires 10 minutes after it is created"`
}

type Exchange struct {
	Code string `json:"code" minLength:"1" maxLength:"32" doc:"Install code from the website; case, spaces and hyphens are ignored" example:"K7QX-2M9P"`
}

type ExchangeRequest struct {
	Body Exchange
}

type Installation struct {
	Token  string `json:"token" doc:"Personal token of the plugin, returned only once"`
	Email  string `json:"email" doc:"Email of the member the token belongs to"`
	Config Config `json:"config" doc:"Settings in effect for the member, the same as GET /v1/config"`
}
