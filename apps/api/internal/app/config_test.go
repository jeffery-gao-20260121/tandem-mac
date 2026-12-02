package app

import (
	"strings"
	"testing"
)

func TestLoadChecksTheSecretAndTheOrigin(t *testing.T) {
	for name, value := range map[string]string{
		"DATABASE_URL":                   "postgres://localhost/tandem",
		"AUTH_MICROSOFT_ENTRA_ID_ID":     "client",
		"AUTH_MICROSOFT_ENTRA_ID_SECRET": "secret",
		"AUTH_MICROSOFT_ENTRA_ID_ISSUER": "https://login.microsoftonline.com/tenant/v2.0",
		"LANGFUSE_BASE_URL":              "http://langfuse:3000",
		"LANGFUSE_PUBLIC_KEY":            "pk",
		"LANGFUSE_SECRET_KEY":            "sk",
	} {
		t.Setenv(name, value)
	}
	cases := []struct {
		origin, secret string
		ok             bool
	}{
		{"https://tandem.example.com", strings.Repeat("s", 32), true},
		{"https://tandem.example.com", "short", false},
		{"tandem.example.com", strings.Repeat("s", 32), false},
	}
	for _, c := range cases {
		t.Setenv("BASE_URL", c.origin)
		t.Setenv("AUTH_SECRET", c.secret)
		if _, err := Load(); (err == nil) != c.ok {
			t.Errorf("%s %s: error = %v", c.origin, c.secret, err)
		}
	}
}
