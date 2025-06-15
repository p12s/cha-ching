package postgres

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
)

var _ Ping = (*PingPsql)(nil)

type Ping interface {
	Ping(c context.Context) error
}

type PingPsql struct {
	db *sqlx.DB
}

func NewPingPsql(db *sqlx.DB) *PingPsql {
	return &PingPsql{db: db}
}

func (r *PingPsql) Ping(c context.Context) error {
	if err := r.db.PingContext(c); err != nil {
		return fmt.Errorf("postgres repository ping: %v", err)
	}

	return nil
}
