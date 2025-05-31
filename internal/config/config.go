package config

import (
	"fmt"
	"os"

	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

type Config struct {
	App      App
	Log      Log
	Postgres Postgres
	TGBot    TGBot
	TGChat   TGChat
}

func Get() (*Config, error) {
	err := godotenv.Load()
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("load config: %v", err)
	}

	var cfg Config

	opts := env.Options{
		RequiredIfNoDef:       true,
		Environment:           nil,
		TagName:               "",
		OnSet:                 func(_ string, _ interface{}, _ bool) {},
		Prefix:                "",
		UseFieldNameByDefault: true,
		FuncMap:               nil,
	}

	err = env.ParseWithOptions(&cfg, opts)
	if err != nil {
		return nil, fmt.Errorf("parse config: %v", err)
	}

	return &cfg, nil
}
