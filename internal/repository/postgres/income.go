package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/p12s/cha-ching/internal/model"
)

var _ Income = (*IncomePsql)(nil)

type Income interface {
	GetIncomes(c context.Context, date time.Time) ([]*model.Income, error)
}

type IncomePsql struct {
	db *sqlx.DB
}

func NewIncomePsql(db *sqlx.DB) *IncomePsql {
	return &IncomePsql{db: db}
}

func (r *IncomePsql) GetIncomes(c context.Context, date time.Time) ([]*model.Income, error) {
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

	var items []*model.Income

	err := r.db.SelectContext(c, &items, query, date)
	if err != nil {
		return nil, fmt.Errorf("get incomes: %v", err)
	}

	return items, nil
}
