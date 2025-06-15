package postgres

import (
	"github.com/jmoiron/sqlx"
)

//go:generate mockgen -destination mock/mock.go -package postgres github.com/p12s/cha-ching/internal/repository/postgres IncomeRepository,Ping
type Repo struct {
	IncomeRepository
	Ping
}

func NewRepo(db *sqlx.DB) *Repo {
	return &Repo{
		IncomeRepository: NewIncomePsql(db),
		Ping:             NewPingPsql(db),
	}
}
