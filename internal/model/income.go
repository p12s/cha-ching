package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type Income struct {
	ID           int             `json:"id"           db:"id"`
	Amount       decimal.Decimal `json:"amount"       db:"amount"`
	CurrencyCode string          `json:"currencyCode" db:"currency_code"`
	Date         time.Time       `json:"date"         db:"date"`
	SourceID     int             `json:"sourceId"     db:"source_id"`
	TgId         int64           `json:"tgId"     db:"tg_id"`
	CreatedAt    time.Time       `json:"createdAt"    db:"created_at"`
}
