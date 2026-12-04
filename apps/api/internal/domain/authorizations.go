package domain

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net/url"
	"strings"
	"time"
)

const (
	CodeGrant       = "authorization_code"
	CodeLifetime    = time.Minute
	ChallengeMethod = "S256"
	codeSecret      = 43
	verifierSymbols = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~"
)

var loopbacks = []string{"127.0.0.1", "::1", "localhost"}

type Code struct {
	Client    string
	Redirect  string
	Challenge string
	Expires   time.Time
	Used      *time.Time
}

type Redemption struct {
	Client   string
	Redirect string
	Verifier string
}

func MintCode() string {
	return Random(codeSecret)
}

func Loopback(uri string) bool {
	target, err := url.Parse(uri)
	if err != nil || target.Scheme != "http" || target.User != nil || target.Fragment != "" || target.Opaque != "" {
		return false
	}
	host := strings.ToLower(target.Hostname())
	for _, loopback := range loopbacks {
		if host == loopback {
			return true
		}
	}
	return false
}

func Verify(verifier, challenge string) bool {
	if len(verifier) < 43 || len(verifier) > 128 || strings.Trim(verifier, verifierSymbols) != "" {
		return false
	}
	sum := sha256.Sum256([]byte(verifier))
	return subtle.ConstantTimeCompare([]byte(base64.RawURLEncoding.EncodeToString(sum[:])), []byte(challenge)) == 1
}

func (c Code) Redeem(r Redemption, now time.Time) error {
	switch {
	case c.Used != nil:
		return Refusal{Code: "invalid_grant", Message: "The authorization code was already used"}
	case !now.Before(c.Expires):
		return Refusal{Code: "invalid_grant", Message: "The authorization code has expired; start the sign-in again"}
	case r.Client != c.Client:
		return Refusal{Code: "invalid_grant", Message: "The authorization code was issued to another client"}
	case r.Redirect != c.Redirect:
		return Refusal{Code: "invalid_grant", Message: "redirect_uri differs from the one the code was issued for"}
	case !Verify(r.Verifier, c.Challenge):
		return Refusal{Code: "invalid_grant", Message: "code_verifier does not match the code challenge"}
	}
	return nil
}
