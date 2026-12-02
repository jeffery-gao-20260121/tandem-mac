package models

import "net/http"

type LoginInput struct {
	Next string `query:"next" doc:"Path on this site to return to after the sign-in, / by default"`
}

type CallbackInput struct {
	State   string `query:"state" doc:"State generated when the sign-in started"`
	Code    string `query:"code" doc:"Authorization code from Entra"`
	Attempt string `cookie:"tandem_login" hidden:"true"`
}

type Redirect struct {
	Location string        `header:"Location" doc:"Redirect target"`
	Cookies  []http.Cookie `header:"Set-Cookie" doc:"Cookies of the sign-in attempt and the session"`
}

type Logout struct {
	Cookie http.Cookie `header:"Set-Cookie" doc:"Clears the session cookie"`
}
