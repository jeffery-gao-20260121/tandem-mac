package domain

import (
	"strings"
	"time"
	"unicode"
)

const (
	Client          = "tandem-plugin"
	DeviceGrant     = "urn:ietf:params:oauth:grant-type:device_code"
	DeviceLifetime  = 10 * time.Minute
	DeviceInterval  = 5
	deviceSlowdown  = 5
	deviceSecret    = 43
	userCodeLength  = 8
	userCodeSymbols = "BCDFGHJKLMNPQRSTVWXZ"
)

type Device struct {
	Expires  time.Time
	Interval int32
	Polled   *time.Time
	Approved *bool
}

type Refusal struct {
	Code    string
	Message string
}

func (r Refusal) Error() string {
	return r.Message
}

func (d Device) Poll(now time.Time) (Device, error) {
	switch {
	case !now.Before(d.Expires):
		return d, Refusal{Code: "expired_token", Message: "The device code has expired; start the sign-in again"}
	case d.Approved != nil && !*d.Approved:
		return d, Refusal{Code: "access_denied", Message: "The member denied the request"}
	case d.Approved != nil:
		return d, nil
	}
	last := d.Polled
	d.Polled = &now
	if last != nil && now.Sub(*last) < time.Duration(d.Interval)*time.Second {
		d.Interval += deviceSlowdown
		return d, Refusal{Code: "slow_down", Message: "Polling too fast; wait 5 more seconds between requests"}
	}
	return d, Refusal{Code: "authorization_pending", Message: "The member has not decided yet"}
}

func MintDeviceCode() string {
	return Random(deviceSecret)
}

func MintUserCode() string {
	return draw(userCodeSymbols, userCodeLength)
}

func ParseUserCode(input string) (string, bool) {
	var code strings.Builder
	for _, r := range strings.ToUpper(input) {
		switch {
		case r == '-' || unicode.IsSpace(r):
		case strings.ContainsRune(userCodeSymbols, r):
			code.WriteRune(r)
		default:
			return "", false
		}
	}
	return code.String(), code.Len() == userCodeLength
}

func FormatUserCode(code string) string {
	return code[:userCodeLength/2] + "-" + code[userCodeLength/2:]
}
