package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

type Config struct {
	App      App
	Log      Log
	Postgres Postgres
	Runtime  Runtime
	Schedule Schedule
	Tg       Tg
}

func Get() (*Config, error) {
	const optionalEnvFile = ".env"

	err := godotenv.Load(optionalEnvFile)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("load config: %v", err)
	}

	var cfg Config

	err = env.Parse(&cfg)
	if err != nil {
		return nil, fmt.Errorf("parse config: %v", err)
	}

	return &cfg, nil
}
