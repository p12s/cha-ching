package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	_ "github.com/lib/pq"
	migrate "github.com/rubenv/sql-migrate"
	_ "go.uber.org/automaxprocs"
	"go.uber.org/zap"

	"github.com/p12s/cha-ching/internal/client/telegram"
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
	c, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	cfg, err := config.Get()
	if err != nil {
		return fmt.Errorf("config: %v", err)
	}

	err = logger.Init(logger.NewOptions(cfg.Log.Level,
		logger.WithColorMode(cfg.Log.Color),
	))
	if err != nil {
		return fmt.Errorf("logger init fail: %v", err)
	}
	defer logger.Sync()

	postgresDB, err := postgres.New(c, cfg.Postgres)
	if err != nil {
		panic(err)
	}
	defer postgresDB.Close()

	repo := postgres.NewRepo(postgresDB)

	useCases := usecase.New(usecase.NewOptions(
		usecase.WithPostgresRepo(repo)))

	httpHandler := rest.New(useCases)

	srv, err := server.NewServer(server.NewOptions(
		server.WithCfg(*cfg),
		server.WithUc(*useCases),
		server.WithRestHandler(*httpHandler),
	))
	if err != nil {
		panic(err)
	}

	// Инициализация Telegram сервиса и раннера
	telegramService, err := telegram.NewTelegramService(*cfg)
	if err != nil {
		log.Printf("Failed to create telegram service: %v", err)
		// Можно продолжить без Telegram уведомлений
	} else {
		incomeRunner := runner.NewRunner(zap.L(), repo, telegramService)
		err = incomeRunner.Start()
		if err != nil {
			log.Printf("Failed to start runner: %v", err)
		} else {
			log.Println("Income runner started successfully")
			defer incomeRunner.Stop()
		}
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
