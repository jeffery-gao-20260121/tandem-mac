package app

import (
	"errors"
	"fmt"
	"net/url"

	"github.com/caarlos0/env/v11"

	"github.com/mspbots/tandem/apps/api/internal/clients"
)

type Config struct {
	Origin   string           `env:"BASE_URL,required"`
	Database string           `env:"DATABASE_URL,required"`
	Secret   string           `env:"AUTH_SECRET,required"`
	Admin    string           `env:"BOOTSTRAP_ADMIN_EMAIL"`
	Identity clients.Identity `envPrefix:"AUTH_MICROSOFT_ENTRA_ID_"`
	Langfuse Langfuse         `envPrefix:"LANGFUSE_"`
}

type Langfuse struct {
	URL    string `env:"BASE_URL,required"`
	Public string `env:"PUBLIC_KEY,required"`
	Secret string `env:"SECRET_KEY,required"`
}

func Load() (Config, error) {
	c, err := env.ParseAs[Config]()
	if err != nil {
		return c, fmt.Errorf("读取环境变量失败：%w", err)
	}
	if len(c.Secret) < 32 {
		return c, errors.New("AUTH_SECRET 至少要 32 个字符")
	}
	if origin, err := url.Parse(c.Origin); err != nil || origin.Scheme == "" || origin.Host == "" {
		return c, fmt.Errorf("BASE_URL 无效：%q", c.Origin)
	}
	return c, nil
}
