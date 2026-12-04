package models

import "time"

type DeviceInput struct {
	Client string `json:"client_id,omitempty" doc:"Client ID, tandem-plugin" example:"tandem-plugin"`
}

type DeviceRequest struct {
	Body DeviceInput `contentType:"application/x-www-form-urlencoded"`
}

type Authorization struct {
	DeviceCode   string `json:"device_code" doc:"Device code the plugin polls POST /v1/token with; works once"`
	UserCode     string `json:"user_code" doc:"Code the member confirms on the verification page" example:"WDJB-MJHT"`
	Verification string `json:"verification_uri" format:"uri" doc:"Verification page"`
	Complete     string `json:"verification_uri_complete" format:"uri" doc:"Verification page with the user code filled in"`
	Expires      int    `json:"expires_in" doc:"Seconds the codes stay valid"`
	Interval     int    `json:"interval" doc:"Seconds to wait between polls"`
}

type TokenInput struct {
	GrantType  string `json:"grant_type,omitempty" doc:"urn:ietf:params:oauth:grant-type:device_code"`
	DeviceCode string `json:"device_code,omitempty" doc:"Device code from POST /v1/device"`
	Client     string `json:"client_id,omitempty" doc:"Client ID, tandem-plugin"`
}

type TokenRequest struct {
	Body TokenInput `contentType:"application/x-www-form-urlencoded"`
}

type Grant struct {
	Token string `json:"access_token" doc:"Personal token of the plugin, returned only once"`
	Type  string `json:"token_type" enum:"Bearer" doc:"Token type"`
	Email string `json:"email" doc:"Email of the member the token belongs to"`
}

type Refusal struct {
	Status      int    `json:"-"`
	Code        string `json:"error" enum:"invalid_request,invalid_client,invalid_grant,unsupported_grant_type,authorization_pending,slow_down,access_denied,expired_token" doc:"Error code of RFC 6749 and RFC 8628"`
	Description string `json:"error_description" doc:"Explanation"`
}

func (r *Refusal) Error() string {
	return r.Description
}

func (r *Refusal) GetStatus() int {
	return r.Status
}

type DeviceQuery struct {
	UserCode string `query:"user_code" required:"true" maxLength:"32" doc:"User code shown by the plugin; case, spaces and hyphens are ignored" example:"WDJB-MJHT"`
}

type Device struct {
	Client  string    `json:"client_id" doc:"Client that asks for a personal token"`
	Created time.Time `json:"created_at" doc:"When the client asked"`
	Expires time.Time `json:"expires_at" doc:"When the request expires"`
}

type Decision struct {
	UserCode string `json:"user_code" minLength:"1" maxLength:"32" doc:"User code shown by the plugin; case, spaces and hyphens are ignored" example:"WDJB-MJHT"`
	Approve  bool   `json:"approve" doc:"true issues a personal token of the current organization and member to the client, false denies it"`
}

type DecisionRequest struct {
	Body Decision
}
