package config

import (
	"account/internal/storage"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	PostgresConfig storage.PostgresConfig
}

func NewConfig() (*Config, error) {
	if err := godotenv.Load("internal/config/.env"); err != nil {
		return nil, err
	}
	cfg := &Config{}

	if err := env.Parse(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
