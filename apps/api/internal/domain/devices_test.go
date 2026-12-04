package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestUserCode(t *testing.T) {
	code := MintUserCode()
	if len(code) != userCodeLength || strings.Trim(code, userCodeSymbols) != "" {
		t.Fatalf("minted %q", code)
	}
	shown := FormatUserCode(code)
	if parsed, valid := ParseUserCode(" " + strings.ToLower(shown) + " "); !valid || parsed != code {
		t.Fatalf("%q parsed to %q, %v", shown, parsed, valid)
	}
	for _, input := range []string{"WDJB-MJH", "WDJB-MJHTX", "WDJB-MJH1", "AEIO-UBCD"} {
		if _, valid := ParseUserCode(input); valid {
			t.Errorf("%q was accepted", input)
		}
	}
}

func TestPoll(t *testing.T) {
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	expires := now.Add(DeviceLifetime)
	yes, no := true, false
	recent := now.Add(-2 * time.Second)
	earlier := now.Add(-6 * time.Second)
	cases := []struct {
		name     string
		device   Device
		code     string
		interval int32
	}{
		{"first poll", Device{Expires: expires, Interval: 5}, "authorization_pending", 5},
		{"after the interval", Device{Expires: expires, Interval: 5, Polled: &earlier}, "authorization_pending", 5},
		{"too fast", Device{Expires: expires, Interval: 5, Polled: &recent}, "slow_down", 10},
		{"denied", Device{Expires: expires, Interval: 5, Approved: &no}, "access_denied", 5},
		{"expired", Device{Expires: now, Interval: 5, Approved: &yes}, "expired_token", 5},
		{"approved", Device{Expires: expires, Interval: 5, Polled: &recent, Approved: &yes}, "", 5},
	}
	for _, c := range cases {
		polled, err := c.device.Poll(now)
		var refusal Refusal
		switch {
		case c.code == "" && err != nil:
			t.Errorf("%s: %v", c.name, err)
		case c.code != "" && (!errors.As(err, &refusal) || refusal.Code != c.code):
			t.Errorf("%s: %v", c.name, err)
		case polled.Interval != c.interval:
			t.Errorf("%s: interval %d", c.name, polled.Interval)
		}
	}
}
