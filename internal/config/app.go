package config

type App struct {
	Mode string `env:"APP_MODE"`
	Port int    `env:"APP_PORT"`
}
