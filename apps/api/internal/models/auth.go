package models

import "net/http"

type LoginInput struct {
	Next string `query:"next" doc:"Path on this site to return to after the sign-in, / by default"`
}

type CallbackInput struct {
	State   string `query:"state" doc:"State generated when the sign-in started"`
	Code    string `query:"code" doc:"Authorization code from the identity provider"`
	Error   string `query:"error" doc:"Error code from the identity provider"`
	Attempt string `cookie:"tandem_login" hidden:"true"`
}

type LinkInput struct {
	Token string `query:"token" required:"true" doc:"Token of the one-time login link"`
}

type Password struct {
	Password string `json:"password" minLength:"1" maxLength:"1024" doc:"Password of the administrator, the ADMIN_PASSWORD of the deployment"`
}

type PasswordRequest struct {
	Body Password
}

type Redirect struct {
	Location string        `header:"Location" doc:"Redirect target"`
	Cookies  []http.Cookie `header:"Set-Cookie" doc:"Cookies of the sign-in attempt and the session"`
}

type Logout struct {
	Cookie http.Cookie `header:"Set-Cookie" doc:"Clears the session cookie"`
}

type Methods struct {
	Methods []string `json:"methods" enum:"oidc,password" doc:"Sign-in methods of the website: oidc for members through the identity provider at GET /api/auth/login, password for the administrator at POST /api/auth/admin"`
}
