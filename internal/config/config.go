package config

import (
	"fmt"

	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

type Config struct {
	App    App
	TGBot  TGBot
	TGChat TGChat
}

func Get() (*Config, error) {
	err := godotenv.Load(".env")
	if err != nil {
		return nil, fmt.Errorf("load config: %v", err)
	}

	cfg := Config{}
	err = env.ParseWithOptions(&cfg, env.Options{RequiredIfNoDef: true})
	if err != nil {
		return nil, fmt.Errorf("parse config: %v", err)
	}

	return &cfg, nil
}
