package app

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net/mail"
	"net/url"
	"os"

	"github.com/caarlos0/env/v11"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

const file = ".env"

type Config struct {
	Origin   string `env:"BASE_URL,notEmpty"`
	Database string `env:"DATABASE_URL,notEmpty"`
	Secret   string `env:"AUTH_SECRET,notEmpty"`
	Admin    string `env:"BOOTSTRAP_ADMIN_EMAIL"`
	Entra    Entra
	Langfuse Langfuse
}

type Entra struct {
	Client string `env:"AUTH_MICROSOFT_ENTRA_ID_ID,notEmpty"`
	Secret string `env:"AUTH_MICROSOFT_ENTRA_ID_SECRET,notEmpty"`
	Issuer string `env:"AUTH_MICROSOFT_ENTRA_ID_ISSUER,notEmpty"`
}

type Langfuse struct {
	URL    string `env:"LANGFUSE_BASE_URL,notEmpty"`
	Public string `env:"LANGFUSE_PUBLIC_KEY,notEmpty"`
	Secret string `env:"LANGFUSE_SECRET_KEY,notEmpty"`
}

func Load() (Config, error) {
	values, err := godotenv.Read(file)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("read %s: %w", file, err)
	}
	if values == nil {
		values = map[string]string{}
	}
	maps.Copy(values, env.ToMap(os.Environ()))
	c, err := env.ParseAsWithOptions[Config](env.Options{Environment: values})
	if err != nil {
		return c, fmt.Errorf("read environment variables: %w", err)
	}
	return c, c.check()
}

func (c Config) check() error {
	var problems []error
	if len(c.Secret) < 32 {
		problems = append(problems, errors.New("AUTH_SECRET must be at least 32 characters"))
	}
	if _, err := pgxpool.ParseConfig(c.Database); err != nil {
		problems = append(problems, fmt.Errorf("DATABASE_URL is invalid: %w", err))
	}
	for _, address := range []struct{ name, value string }{
		{"BASE_URL", c.Origin},
		{"AUTH_MICROSOFT_ENTRA_ID_ISSUER", c.Entra.Issuer},
		{"LANGFUSE_BASE_URL", c.Langfuse.URL},
	} {
		if parsed, err := url.Parse(address.value); err != nil || parsed.Scheme == "" || parsed.Host == "" {
			problems = append(problems, fmt.Errorf("%s is not an absolute URL: %q", address.name, address.value))
		}
	}
	if c.Admin != "" {
		if _, err := mail.ParseAddress(c.Admin); err != nil {
			problems = append(problems, fmt.Errorf("BOOTSTRAP_ADMIN_EMAIL is not an email address: %q", c.Admin))
		}
	}
	return errors.Join(problems...)
}
