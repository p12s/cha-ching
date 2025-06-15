//go:build integration

package integration

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	migrate "github.com/rubenv/sql-migrate"
	"github.com/testcontainers/testcontainers-go"
	psql "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/p12s/cha-ching/internal/config"
	"github.com/p12s/cha-ching/internal/repository/postgres"
)

const (
	postgresImage  = "postgres:16.9-alpine3.21"
	dbName         = "name"
	dbUser         = "user"
	dbPassword     = "pass"
	dbDriver       = "postgres"
	dbOccurrence   = 2
	schema         = "public"
	dialect        = "postgres"
	migrationDir   = "../../repository/postgres/migrations"
	migrationTable = "migrations"
	startupTimeout = 5 * time.Second
)

var migrationLock sync.Mutex

func PrepareDB(c context.Context, t *testing.T) *psql.PostgresContainer {
	t.Helper()

	psqlContainer, err := psql.Run(c,
		postgresImage,
		psql.WithDatabase(dbName),
		psql.WithUsername(dbUser),
		psql.WithPassword(dbPassword),
		psql.WithSQLDriver(dbDriver),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(dbOccurrence).
				WithStartupTimeout(startupTimeout)),
	)
	if err != nil {
		t.Fatalf("postgres testcontainer run: %v", err)
	}

	migrationLock.Lock()
	{
		cfg, err := ExtractPostgresConfig(c, psqlContainer)
		if err != nil {
			t.Fatalf("postgres testcontainer, extract config: %v", err)
		}

		var psqlDB *sqlx.DB
		if psqlDB, err = postgres.New(cfg); err != nil {
			t.Fatalf("postgres testcontainer, new postgres: %v", err)
		}

		migrate.SetSchema(schema)
		migrate.SetTable(migrationTable)

		migrations := &migrate.FileMigrationSource{Dir: migrationDir}

		_, err = migrate.Exec(psqlDB.DB, dialect, migrations, migrate.Up)
		if err != nil {
			t.Fatalf("postgres testcontainer, migrate exec: %v", err)
		}
	}
	migrationLock.Unlock()

	return psqlContainer
}

const dbConnStrParts = 4

func ExtractPostgresConfig(c context.Context, psqlContainer *psql.PostgresContainer) (config.Postgres, error) {
	if nil == psqlContainer {
		return config.Postgres{}, errors.New("extract config, psql container can't be nil")
	}

	connStr, err := psqlContainer.ConnectionString(c)
	if err != nil {
		return config.Postgres{}, fmt.Errorf("extract config, invalid connection string: %s", connStr)
	}

	args := strings.Split(connStr, ":") // postgres://user:pass@127.0.0.1:32804/name?
	if len(args) != dbConnStrParts {
		return config.Postgres{}, fmt.Errorf("extract config, not %d parts: `%s`", dbConnStrParts, connStr)
	}

	dbUser := strings.TrimPrefix(args[1], "//")                      // user
	dbPass := strings.Split(args[2], "@")[0]                         // pass@127.0.0.1
	dbHost := strings.Split(args[2], "@")[1]                         // pass@127.0.0.1
	dbPortStr := strings.Split(args[3], "/")[0]                      // 32804/name?
	dbName := strings.TrimRight(strings.Split(args[3], "/")[1], "?") // 32804/name?

	dbPort, err := strconv.Atoi(dbPortStr)
	if err != nil {
		return config.Postgres{}, fmt.Errorf("extract config, invalid port: `%s`", dbPortStr)
	}

	return config.Postgres{
		User:     dbUser,
		Password: dbPass,
		Host:     dbHost,
		Port:     dbPort,
		DbName:   dbName,
	}, nil
}
