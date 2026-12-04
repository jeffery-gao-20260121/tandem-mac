package app

import (
	"strings"
	"testing"
)

func TestOIDC(t *testing.T) {
	cases := []struct {
		name    string
		oidc    map[string]string
		want    *OIDC
		missing []string
	}{
		{"all three", map[string]string{"OIDC_ISSUER": "https://login.example.com", "OIDC_CLIENT_ID": "tandem", "OIDC_CLIENT_SECRET": "secret"}, &OIDC{Issuer: "https://login.example.com", Client: "tandem", Secret: "secret"}, nil},
		{"none", nil, nil, nil},
		{"issuer only", map[string]string{"OIDC_ISSUER": "https://login.example.com"}, nil, []string{"OIDC_CLIENT_ID", "OIDC_CLIENT_SECRET"}},
		{"secret missing", map[string]string{"OIDC_ISSUER": "https://login.example.com", "OIDC_CLIENT_ID": "tandem"}, nil, []string{"OIDC_CLIENT_SECRET"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for key, value := range map[string]string{
				"BASE_URL":            "http://localhost:39300",
				"DATABASE_URL":        "postgres://localhost:5432/tandem",
				"AUTH_SECRET":         strings.Repeat("s", 32),
				"ADMIN_PASSWORD":      strings.Repeat("p", 12),
				"LANGFUSE_BASE_URL":   "http://localhost:3200",
				"LANGFUSE_PUBLIC_KEY": "pk",
				"LANGFUSE_SECRET_KEY": "sk",
				"OIDC_ISSUER":         "",
				"OIDC_CLIENT_ID":      "",
				"OIDC_CLIENT_SECRET":  "",
			} {
				t.Setenv(key, value)
			}
			for key, value := range c.oidc {
				t.Setenv(key, value)
			}
			config, err := Load()
			if c.missing != nil {
				for _, key := range []string{"OIDC_ISSUER", "OIDC_CLIENT_ID", "OIDC_CLIENT_SECRET"} {
					named := err != nil && strings.Contains(err.Error(), `"`+key+`"`)
					if named != strings.Contains(strings.Join(c.missing, " "), key) {
						t.Errorf("%s named in %v", key, err)
					}
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if (config.OIDC == nil) != (c.want == nil) || config.OIDC != nil && *config.OIDC != *c.want {
				t.Errorf("OIDC is %+v, want %+v", config.OIDC, c.want)
			}
		})
	}
}
