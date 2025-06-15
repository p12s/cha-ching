package config

type Runtime struct {
	MaxProcs int `env:"RUNTIME_GOMAXPROCS"`
}
