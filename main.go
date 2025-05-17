package main

import (
	"context"

	_ "go.uber.org/automaxprocs"

	"github.com/p12s/cha-ching/internal/config"
	"github.com/p12s/cha-ching/internal/presentation/rest"
	"github.com/p12s/cha-ching/internal/presentation/server"
	"github.com/p12s/cha-ching/internal/usecase"
)

//go:generate go get github.com/swaggo/swag/gen@v1.16.2
//go:generate go get github.com/swaggo/swag/cmd/swag@v1.16.2
//go:generate go run github.com/swaggo/swag/cmd/swag init -g main.go -o ./internal/presentation/spec/swagger

// @title Income tracker
// @version 0.1.0
// @description Automated multi-source income tracker for IT professionals.
func main() {
	c, cleanup := context.WithCancel(context.Background())
	defer cleanup()
	_ = c

	cfg, err := config.Get()
	if err != nil {
		panic(err)
	}

	useCases := usecase.New(usecase.NewOptions(
		usecase.WithSome(true),
	))

	httpHandler := rest.New(useCases)
	srv, err := server.NewServer(server.NewOptions(
		server.WithCfg(*cfg),
		server.WithUc(*useCases),
		server.WithRestHandler(*httpHandler),
	))
	if err != nil {
		panic(err)
	}
	srv.Run()
	srv.WaitShutdown()
}
