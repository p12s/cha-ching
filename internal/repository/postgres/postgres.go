package postgres

import (
	"context"
	"database/sql/driver"
	"fmt"
	"net"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/p12s/cha-ching/internal/config"
)

func New(ctx context.Context, cfg config.Postgres) (*pgxpool.Pool, error) {
	dsn := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable",
		cfg.User,
		cfg.Password,
		net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		cfg.DbName,
	)

	parsedCfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, parsedCfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	return pool, nil
}

type PgxConnector struct {
	conn pgxpool.Conn
}

func NewConnector(conn pgxpool.Conn) *PgxConnector {
	return &PgxConnector{conn: conn}
}

func (c *PgxConnector) Connect(_ context.Context) (driver.Conn, error) {
	return &pgxDriverConn{conn: c.conn}, nil
}

func (c *PgxConnector) Driver() driver.Driver {
	return &pgxDriver{}
}

type pgxDriver struct{}

func (d *pgxDriver) Open(_ string) (driver.Conn, error) {
	return nil, fmt.Errorf("not implemented")
}

type pgxDriverConn struct {
	conn pgxpool.Conn
}

func (c *pgxDriverConn) Prepare(query string) (driver.Stmt, error) {
	return &pgxStmt{conn: c.conn, query: query}, nil
}

func (c *pgxDriverConn) Close() error {
	return nil
}

func (c *pgxDriverConn) Begin() (driver.Tx, error) {
	return nil, fmt.Errorf("not implemented")
}

type pgxStmt struct {
	conn  pgxpool.Conn
	query string
}

func (s *pgxStmt) Close() error {
	return nil
}

func (s *pgxStmt) NumInput() int {
	return -1
}

func (s *pgxStmt) Exec(args []driver.Value) (driver.Result, error) {
	ctx := context.Background()

	_, err := s.conn.Exec(ctx, s.query, convertArgs(args)...)
	if err != nil {
		return nil, fmt.Errorf("exec: %w", err)
	}

	return &pgxResult{}, nil
}

func (s *pgxStmt) Query(args []driver.Value) (driver.Rows, error) {
	ctx := context.Background()

	rows, err := s.conn.Query(ctx, s.query, convertArgs(args)...)
	if err != nil {
		return nil, fmt.Errorf("query: %w", err)
	}

	return &pgxRows{rows: rows}, nil
}

func convertArgs(args []driver.Value) []any {
	result := make([]any, len(args))
	for i, arg := range args {
		result[i] = arg
	}

	return result
}

type pgxResult struct{}

func (r *pgxResult) LastInsertId() (int64, error) {
	return 0, fmt.Errorf("not implemented")
}

func (r *pgxResult) RowsAffected() (int64, error) {
	return 0, fmt.Errorf("not implemented")
}

type pgxRows struct {
	rows pgx.Rows
}

func (r *pgxRows) Columns() []string {
	fields := r.rows.FieldDescriptions()
	result := make([]string, len(fields))

	for i, field := range fields {
		result[i] = field.Name
	}

	return result
}

func (r *pgxRows) Close() error {
	r.rows.Close()

	return nil
}

func (r *pgxRows) Next(dest []driver.Value) error {
	// if !r.rows.Next() {
	//	return fmt.Errorf("psql next, no more rows: %w", err)
	//}
	values := make([]any, len(dest))
	for i := range dest {
		values[i] = &dest[i]
	}

	err := r.rows.Scan(values...)
	if err != nil {
		return fmt.Errorf("psql next: %w", err)
	}

	return nil
}
