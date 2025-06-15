package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type Income struct {
	ID           int             `db:"id" json:"id"`
	Amount       decimal.Decimal `db:"amount" json:"amount"`
	CurrencyCode string          `db:"currency_code" json:"currencyCode"`
	Date         time.Time       `db:"date" json:"date"`
	SourceID     int             `db:"source_id" json:"sourceId"`
	CreatedAt    time.Time       `db:"created_at" json:"createdAt"`
}
