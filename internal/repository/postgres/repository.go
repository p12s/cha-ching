package postgres

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:generate mockgen -destination mock/mock.go -package postgres github.com/p12s/cha-ching/internal/repository/postgres Ping,IncomeRepository
type Repo struct {
	Ping
	IncomeRepository
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{
		Ping:             NewPingPsql(pool),
		IncomeRepository: NewIncomePsql(pool),
	}
}
