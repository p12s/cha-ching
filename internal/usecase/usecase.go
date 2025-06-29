package usecase

import (
	"github.com/p12s/cha-ching/internal/client/tg"
	"github.com/p12s/cha-ching/internal/repository/postgres"
)

//go:generate mockgen -destination mock/mock.go -package usecase github.com/p12s/cha-ching/internal/usecase Chat,Income,Ping
type UseCase struct {
	Chat
	Income
	Ping
}

//go:generate options-gen -out-filename=usecase_options.gen.go -from-struct=Options
type Options struct {
	postgresRepo *postgres.Repo `validate:"required"`
	tg           *tg.Tg         `validate:"required"`
}

func New(opts Options) *UseCase {
	return &UseCase{
		Chat:   NewChatUC(opts.tg),
		Income: NewIncomeUC(&opts.postgresRepo.Income, opts.tg),
		Ping:   NewPingUC(opts.postgresRepo.Ping),
	}
}
