package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"syscall"

	_ "github.com/lib/pq"
	migrate "github.com/rubenv/sql-migrate"
	_ "go.uber.org/automaxprocs"

	"github.com/p12s/cha-ching/internal/client/tg"
	"github.com/p12s/cha-ching/internal/config"
	"github.com/p12s/cha-ching/internal/logger"
	"github.com/p12s/cha-ching/internal/presentation/rest"
	"github.com/p12s/cha-ching/internal/repository/postgres"
	"github.com/p12s/cha-ching/internal/runner"
	"github.com/p12s/cha-ching/internal/server"
	"github.com/p12s/cha-ching/internal/usecase"
)

//go:generate go get github.com/swaggo/swag/gen@v1.16.2
//go:generate go get github.com/swaggo/swag/cmd/swag@v1.16.2
//go:generate go run github.com/swaggo/swag/cmd/swag init -g main.go -o ./internal/presentation/spec/swagger

// @title Income tracker
// @version 0.1.0
// @description Automated multi-source income tracker for IT professionals.
func main() {
	tryMigrate()

	if err := run(); err != nil {
		panic(err)
	}
}

func run() error {
	c, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg, err := config.Get()
	if err != nil {
		return fmt.Errorf("config: %v", err)
	}

	runtime.GOMAXPROCS(cfg.Runtime.MaxProcs)

	err = logger.Init(logger.NewOptions(cfg.Log.Level,
		logger.WithColorMode(cfg.Log.Color),
	))
	if err != nil {
		return fmt.Errorf("logger init fail: %v", err)
	}
	defer logger.Sync()

	postgresDB, err := postgres.New(cfg.Postgres)
	if err != nil {
		panic(err)
	}
	defer postgresDB.Close()

	repo := postgres.NewRepo(postgresDB)

	tgClient, err := tg.NewClient(cfg.Tg)
	if err != nil {
		log.Printf("tg client: %v", err)
	}

	telegram := tg.NewTg(tgClient)

	uc := usecase.New(usecase.NewOptions(
		usecase.WithPostgresRepo(repo),
		usecase.WithTg(telegram)))

	httpHandler := rest.New(uc)

	srv, err := server.NewServer(server.NewOptions(
		server.WithCfg(*cfg),
		server.WithUc(*uc),
		server.WithRestHandler(*httpHandler),
	))
	if err != nil {
		panic(err)
	}

	schedule := runner.NewRunner(runner.NewOptions(
		runner.WithCfg(&cfg.Schedule),
		runner.WithRepo(repo),
		runner.WithUc(uc),
	))
	defer schedule.Stop()

	err = schedule.StartIncome(c)
	if err != nil {
		log.Printf("schedule start income: %v", err)
	}

	srv.Run()
	srv.WaitShutdown()

	done := make(chan os.Signal, 1)
	signal.Notify(done, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	<-done

	return nil
}

func tryMigrate() {
	cfg, err := config.Get()
	if err != nil {
		panic(err)
	}

	migrateCommand := flag.String("migrate", "", "available command: 'up', 'down'")
	flag.Parse()
	args := flag.Args()

	if *migrateCommand != "" {
		log.Println("starting database migration")

		var maxDownCount int

		var err error

		switch *migrateCommand {
		case "up":
			err = runMigrate(cfg.Postgres, migrate.Up, maxDownCount)
		case "down":
			if len(args) > 0 {
				maxDownCount, err = strconv.Atoi(args[0])
				if err != nil {
					break
				}
			}

			err = runMigrate(cfg.Postgres, migrate.Down, maxDownCount)
		default:
			err = errors.New("unknown migration command. Available commands: 'up', 'down'")
		}

		if err != nil {
			panic(fmt.Sprintf("migration failed: %v", err))
		}

		os.Exit(0)
	}
}

func runMigrate(cfg config.Postgres, direction migrate.MigrationDirection, maxStep int) error {
	postgresDB, err := postgres.NewMigrate(cfg)
	if err != nil {
		return fmt.Errorf("run migrate, new psql: %v", err)
	}
	defer postgresDB.Close()

	count, err := postgresDB.RunMigrate(direction, maxStep)
	if err != nil {
		return fmt.Errorf("run migrate: %v", err)
	}

	if count > 0 {
		log.Printf("%d migrations completed successfully.\n", count)
	} else {
		log.Println("", "no new migrations for exec.")
	}

	return nil
}
