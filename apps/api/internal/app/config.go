package app

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net/url"
	"os"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/caarlos0/env/v11"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

const file = ".env"

type Config struct {
	Origin   string `env:"BASE_URL,notEmpty"`
	Database string `env:"DATABASE_URL,notEmpty"`
	Secret   string `env:"AUTH_SECRET,notEmpty"`
	Password string `env:"ADMIN_PASSWORD,notEmpty"`
	OIDC     *OIDC  `env:"-"`
	Langfuse Langfuse
}

type OIDC struct {
	Issuer string `env:"OIDC_ISSUER,notEmpty"`
	Client string `env:"OIDC_CLIENT_ID,notEmpty"`
	Secret string `env:"OIDC_CLIENT_SECRET,notEmpty"`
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
	options := env.Options{Environment: values}
	c, err := env.ParseAsWithOptions[Config](options)
	if err == nil {
		c.OIDC, err = optional[OIDC](options)
	}
	if err != nil {
		return c, fmt.Errorf("read environment variables: %w", err)
	}
	return c, c.check()
}

func optional[T any](options env.Options) (*T, error) {
	fields, err := env.GetFieldParamsWithOptions(new(T), options)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(fields))
	for _, field := range fields {
		keys = append(keys, field.Key)
	}
	if !slices.ContainsFunc(keys, func(key string) bool { return options.Environment[key] != "" }) {
		return nil, nil
	}
	value, err := env.ParseAsWithOptions[T](options)
	if err != nil {
		return nil, fmt.Errorf("set all of %s or none of them: %w", strings.Join(keys, ", "), err)
	}
	return &value, nil
}

func (c Config) check() error {
	var problems []error
	if utf8.RuneCountInString(c.Secret) < 32 {
		problems = append(problems, errors.New("AUTH_SECRET must be at least 32 characters"))
	}
	if utf8.RuneCountInString(c.Password) < 12 {
		problems = append(problems, errors.New("ADMIN_PASSWORD must be at least 12 characters"))
	}
	if _, err := pgxpool.ParseConfig(c.Database); err != nil {
		problems = append(problems, fmt.Errorf("DATABASE_URL is invalid: %w", err))
	}
	addresses := map[string]string{"BASE_URL": c.Origin, "LANGFUSE_BASE_URL": c.Langfuse.URL}
	if c.OIDC != nil {
		addresses["OIDC_ISSUER"] = c.OIDC.Issuer
	}
	for _, name := range slices.Sorted(maps.Keys(addresses)) {
		if parsed, err := url.Parse(addresses[name]); err != nil || parsed.Scheme == "" || parsed.Host == "" {
			problems = append(problems, fmt.Errorf("%s is not an absolute URL: %q", name, addresses[name]))
		}
	}
	return errors.Join(problems...)
}
