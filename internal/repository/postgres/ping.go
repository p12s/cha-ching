package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

var _ Ping = (*PingPsql)(nil)

type Ping interface {
	Ping(c context.Context) error
}

type PingPsql struct {
	pool *pgxpool.Pool
}

func NewPingPsql(pool *pgxpool.Pool) *PingPsql {
	return &PingPsql{pool: pool}
}

func (r *PingPsql) Ping(c context.Context) error {
	if err := r.pool.Ping(c); err != nil {
		return fmt.Errorf("postgres repository ping: %v", err)
	}

	return nil
}
