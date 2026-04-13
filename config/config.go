package config

import (
	"log/slog"
	"time"

	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

type Config struct {
	HTTP     HTTP
	Cache    Cache
	Provider Provider
}

type HTTP struct {
	Port    int           `env:"HTTP_PORT" envDefault:"8080"`
	Timeout time.Duration `env:"HTTP_TIMEOUT" envDefault:"30s"`
}

type Cache struct {
	TTL time.Duration `env:"CACHE_TTL" envDefault:"1m"`
}

type AirAsiaProvider struct {
	SearchAPIURL string        `env:"AIRASIA_PROVIDER_SEARCH_API_URL"`
	Timeout      time.Duration `env:"AIRASIA_PROVIDER_TIMEOUT"`
	MaxRetries   int           `env:"AIRASIA_PROVIDER_MAX_RETRIES"`
	RateLimitRPS int           `env:"AIRASIA_PROVIDER_RATE_LIMIT_RPS"`
}

type BatikAirProvider struct {
	SearchAPIURL string        `env:"BATIK_AIR_PROVIDER_SEARCH_API_URL"`
	Timeout      time.Duration `env:"BATIK_AIR_PROVIDER_TIMEOUT"`
	MaxRetries   int           `env:"BATIK_AIR_PROVIDER_MAX_RETRIES"`
	RateLimitRPS int           `env:"BATIK_AIR_PROVIDER_RATE_LIMIT_RPS"`
}

type GarudaProvider struct {
	SearchAPIURL string        `env:"GARUDA_PROVIDER_SEARCH_API_URL"`
	Timeout      time.Duration `env:"GARUDA_PROVIDER_TIMEOUT"`
	MaxRetries   int           `env:"GARUDA_PROVIDER_MAX_RETRIES"`
	RateLimitRPS int           `env:"GARUDA_PROVIDER_RATE_LIMIT_RPS"`
}

type LionAirProvider struct {
	SearchAPIURL string        `env:"LION_AIR_PROVIDER_SEARCH_API_URL"`
	Timeout      time.Duration `env:"LION_AIR_PROVIDER_TIMEOUT"`
	MaxRetries   int           `env:"LION_AIR_PROVIDER_MAX_RETRIES"`
	RateLimitRPS int           `env:"LION_AIR_PROVIDER_RATE_LIMIT_RPS"`
}

type Provider struct {
	AirAsiaProvider  AirAsiaProvider
	BatikAirProvider BatikAirProvider
	GarudaProvider   GarudaProvider
	LionAirProvider  LionAirProvider
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		slog.Info(".env file not found, using system environment variables")
	}

	cfg := &Config{}

	opts := env.Options{
		RequiredIfNoDef: false,
	}

	if err := env.ParseWithOptions(cfg, opts); err != nil {
		return nil, err
	}

	return cfg, nil
}
