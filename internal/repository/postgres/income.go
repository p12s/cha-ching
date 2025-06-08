package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Income struct {
	ID           int     `db:"id"`
	Amount       float64 `db:"amount"`
	CurrencyCode string  `db:"currency_code"`
	Date         string  `db:"date"`
	SourceID     int     `db:"source_id"`
	CreatedAt    string  `db:"created_at"`
}

type IncomeWithSource struct {
	Income
	SourceName        string `db:"source_name"`
	SourceDescription string `db:"source_description"`
}

var _ IncomeRepository = (*IncomePsql)(nil)

type IncomeRepository interface {
	GetRecentIncome(ctx context.Context, since time.Time) ([]IncomeWithSource, error)
}

type IncomePsql struct {
	pool *pgxpool.Pool
}

func NewIncomePsql(pool *pgxpool.Pool) *IncomePsql {
	return &IncomePsql{pool: pool}
}

func (r *IncomePsql) GetRecentIncome(ctx context.Context, since time.Time) ([]IncomeWithSource, error) {
	query := `
		SELECT 
			i.id, 
			i.amount, 
			i.currency_code, 
			i.date, 
			i.source_id, 
			i.created_at,
			s.name as source_name,
			s.description as source_description
		FROM income i
		LEFT JOIN income_sources s ON i.source_id = s.id
		WHERE i.created_at >= $1
		ORDER BY i.created_at DESC
	`

	rows, err := r.pool.Query(ctx, query, since)
	if err != nil {
		return nil, fmt.Errorf("failed to query recent income: %w", err)
	}
	defer rows.Close()

	var incomes []IncomeWithSource
	for rows.Next() {
		var income IncomeWithSource
		err := rows.Scan(
			&income.ID,
			&income.Amount,
			&income.CurrencyCode,
			&income.Date,
			&income.SourceID,
			&income.CreatedAt,
			&income.SourceName,
			&income.SourceDescription,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan income row: %w", err)
		}
		incomes = append(incomes, income)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating income rows: %w", err)
	}

	return incomes, nil
}
