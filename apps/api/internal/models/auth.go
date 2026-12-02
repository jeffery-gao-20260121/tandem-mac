package models

import "net/http"

type LoginInput struct {
	Next string `query:"next" doc:"登录后回到的站内路径，默认是 /"`
}

type CallbackInput struct {
	State   string `query:"state" doc:"登录时生成的 state"`
	Code    string `query:"code" doc:"Entra 返回的授权码"`
	Attempt string `cookie:"tandem_login" hidden:"true"`
}

type Redirect struct {
	Location string        `header:"Location" doc:"跳转地址"`
	Cookies  []http.Cookie `header:"Set-Cookie" doc:"登录过程和会话的 cookie"`
}

type Logout struct {
	Cookie http.Cookie `header:"Set-Cookie" doc:"清除会话 cookie"`
}
