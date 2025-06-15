package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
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
	GetRecentIncomes(c context.Context, since time.Time) ([]IncomeWithSource, error)
}

type IncomePsql struct {
	db *sqlx.DB
}

func NewIncomePsql(db *sqlx.DB) *IncomePsql {
	return &IncomePsql{db: db}
}

func (r *IncomePsql) GetRecentIncomes(c context.Context, since time.Time) ([]IncomeWithSource, error) {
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

	var items []IncomeWithSource

	err := r.db.SelectContext(c, &items, query, since)
	if err != nil {
		return nil, fmt.Errorf("get recent incomes: %v", err)
	}

	return items, nil
}
