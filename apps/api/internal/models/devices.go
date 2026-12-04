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
	GrantType  string `json:"grant_type,omitempty" doc:"urn:ietf:params:oauth:grant-type:device_code or authorization_code"`
	DeviceCode string `json:"device_code,omitempty" doc:"Device code from POST /v1/device, for the device code grant"`
	Code       string `json:"code,omitempty" doc:"Authorization code the browser brought to redirect_uri, for the authorization code grant"`
	Redirect   string `json:"redirect_uri,omitempty" doc:"The redirect_uri the code was issued for, for the authorization code grant"`
	Verifier   string `json:"code_verifier,omitempty" doc:"PKCE code verifier of RFC 7636 whose S256 challenge the code was issued for, for the authorization code grant"`
	Client     string `json:"client_id,omitempty" doc:"Client ID, tandem-plugin"`
}

type TokenRequest struct {
	Body TokenInput `contentType:"application/x-www-form-urlencoded"`
}

type AuthorizationInput struct {
	Client    string `json:"client_id" minLength:"1" maxLength:"100" doc:"Client ID, tandem-plugin" example:"tandem-plugin"`
	Redirect  string `json:"redirect_uri" minLength:"1" maxLength:"2000" doc:"Loopback address of the plugin of RFC 8252: http on 127.0.0.1, [::1] or localhost, any port, no fragment" example:"http://127.0.0.1:53682/callback"`
	Challenge string `json:"code_challenge" pattern:"^[A-Za-z0-9_-]{43}$" doc:"PKCE code challenge of RFC 7636: BASE64URL(SHA256(code_verifier)) without padding" example:"E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"`
	Method    string `json:"code_challenge_method" enum:"S256" doc:"PKCE method, only S256"`
	State     string `json:"state,omitempty" maxLength:"500" doc:"Opaque value of the plugin, returned unchanged in the callback"`
}

type Callback struct {
	Location string `json:"location" format:"uri" doc:"redirect_uri with code and state added; send the browser there at once, the code works once within 60 seconds" example:"http://127.0.0.1:53682/callback?code=1Hj2X9&state=af0ifjsldkj"`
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
