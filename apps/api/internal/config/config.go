package config

import "github.com/caarlos0/env/v11"

type Config struct {
	Origin   string   `env:"BASE_URL,required"`
	Database string   `env:"DATABASE_URL,required"`
	Secret   string   `env:"AUTH_SECRET,required"`
	Admin    string   `env:"BOOTSTRAP_ADMIN_EMAIL"`
	Entra    Entra    `envPrefix:"AUTH_MICROSOFT_ENTRA_ID_"`
	Langfuse Langfuse `envPrefix:"LANGFUSE_"`
}

type Entra struct {
	Client string `env:"ID,required"`
	Secret string `env:"SECRET,required"`
	Issuer string `env:"ISSUER,required"`
}

type Langfuse struct {
	URL    string `env:"BASE_URL,required"`
	Public string `env:"PUBLIC_KEY,required"`
	Secret string `env:"SECRET_KEY,required"`
}

func Load() (Config, error) {
	return env.ParseAs[Config]()
}
