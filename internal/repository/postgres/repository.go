package postgres

import (
	"github.com/jmoiron/sqlx"
)

//go:generate mockgen -destination mock/mock.go -package postgres github.com/p12s/cha-ching/internal/repository/postgres Income,Ping
type Repo struct {
	Income
	Ping
}

func NewRepo(db *sqlx.DB) *Repo {
	return &Repo{
		Income: NewIncomePsql(db),
		Ping:   NewPingPsql(db),
	}
}
