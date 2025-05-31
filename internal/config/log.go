package config

type Log struct {
	Level string `env:"LOG_LEVEL"`
	Color bool   `env:"LOG_COLOR"`
}
