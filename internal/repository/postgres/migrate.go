package postgres

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	migrate "github.com/rubenv/sql-migrate"

	"github.com/p12s/cha-ching/internal/config"
)

const (
	Schema                         = "public"
	Dialect                        = "postgres"
	PsqlDriverName                 = "pgx"
	StandardConformingStringsKey   = "standard_conforming_strings"
	StandardConformingStringsValue = "on"
)

type Psql struct {
	cfg config.Postgres
	db  *sqlx.DB
}

func NewMigrate(cfg config.Postgres) (*Psql, error) {
	parsedCfg, err := pgx.ParseConfig(cfg.DataSource())
	if err != nil {
		return nil, fmt.Errorf("psql client parse config: %v", err)
	}

	if nil == parsedCfg {
		return nil, errors.New("pgx parsed config is nil")
	}

	parsedCfg.RuntimeParams = map[string]string{
		StandardConformingStringsKey: StandardConformingStringsValue,
	}

	sqlDB := stdlib.OpenDB(*parsedCfg)
	db := sqlx.NewDb(sqlDB, PsqlDriverName)
	db.SetMaxOpenConns(cfg.MaxConn)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("psql client ping: %v", err)
	}

	return &Psql{cfg: cfg, db: db}, nil
}

func (r *Psql) RunMigrate(direction migrate.MigrationDirection, maxStep int) (int, error) {
	migrate.SetSchema(Schema)
	migrate.SetTable(r.cfg.MigrationTable)
	migrations := &migrate.FileMigrationSource{
		Dir: r.cfg.MigrationDir,
	}

	var count int

	var err error

	switch direction {
	case migrate.Up:
		count, err = migrate.Exec(r.db.DB, Dialect, migrations, direction)
	case migrate.Down:
		count, err = migrate.ExecMax(r.db.DB, Dialect, migrations, direction, maxStep)
	default:
		err = errors.New("unknown direction migration command")
	}

	return count, err
}

func (r *Psql) Close() error {
	if err := r.db.Close(); err != nil {
		return fmt.Errorf("psql close: %v", err)
	}

	return nil
}
