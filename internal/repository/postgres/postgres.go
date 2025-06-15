package postgres

import (
	"fmt"
	"net"
	"strconv"

	"github.com/jmoiron/sqlx"

	"github.com/p12s/cha-ching/internal/config"
)

func New(cfg config.Postgres) (*sqlx.DB, error) {
	hostPort := net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	dsn := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable&binary_parameters=yes",
		cfg.User, cfg.Password, hostPort, cfg.DbName)

	db, err := sqlx.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("postgres db open: %v", err)
	}

	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("postgres db ping: %v", err)
	}

	return db, nil
}
