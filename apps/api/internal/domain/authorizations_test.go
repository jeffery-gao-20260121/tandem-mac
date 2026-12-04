package domain

import (
	"errors"
	"testing"
	"time"
)

const (
	verifier  = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	challenge = "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"
	redirect  = "http://127.0.0.1:53682/callback"
)

func TestLoopback(t *testing.T) {
	for _, uri := range []string{redirect, "http://[::1]:8080/callback", "http://localhost:1/", "http://LOCALHOST/callback?attempt=1", "http://127.0.0.1/"} {
		if !Loopback(uri) {
			t.Errorf("%q was refused", uri)
		}
	}
	for _, uri := range []string{
		"https://127.0.0.1:53682/callback", "http://127.0.0.2/callback", "http://localhost.example.com/callback", "http://example.com/callback",
		"http://user@127.0.0.1/callback", "http://127.0.0.1/callback#done", "http://127.0.0.1:port/callback", "http:///callback", "127.0.0.1:53682/callback", "",
	} {
		if Loopback(uri) {
			t.Errorf("%q was accepted", uri)
		}
	}
}

func TestVerify(t *testing.T) {
	if !Verify(verifier, challenge) {
		t.Fatal("the RFC 7636 example was refused")
	}
	for _, wrong := range []string{verifier[:42], verifier + "!", verifier[1:] + "A", "", challenge} {
		if Verify(wrong, challenge) {
			t.Errorf("%q was accepted", wrong)
		}
	}
}

func TestRedeem(t *testing.T) {
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	code := Code{Client: Client, Redirect: redirect, Challenge: challenge, Expires: now.Add(CodeLifetime)}
	valid := Redemption{Client: Client, Redirect: redirect, Verifier: verifier}
	if err := code.Redeem(valid, now); err != nil {
		t.Fatalf("a fresh code was refused: %v", err)
	}
	used := code
	used.Used = &now
	expired := code
	expired.Expires = now
	cases := map[string]struct {
		code       Code
		redemption Redemption
	}{
		"used once already":  {used, valid},
		"expired":            {expired, valid},
		"another client":     {code, Redemption{Client: "other", Redirect: redirect, Verifier: verifier}},
		"another redirect":   {code, Redemption{Client: Client, Redirect: "http://127.0.0.1:53683/callback", Verifier: verifier}},
		"another verifier":   {code, Redemption{Client: Client, Redirect: redirect, Verifier: verifier[1:] + "A"}},
		"no verifier at all": {code, Redemption{Client: Client, Redirect: redirect}},
	}
	for name, c := range cases {
		var refusal Refusal
		if err := c.code.Redeem(c.redemption, now); !errors.As(err, &refusal) || refusal.Code != "invalid_grant" {
			t.Errorf("%s: %v", name, err)
		}
	}
}
