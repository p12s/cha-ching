package usecase

import "github.com/p12s/cha-ching/internal/repository/postgres"

//go:generate mockgen -destination mock/mock.go -package usecase github.com/p12s/cha-ching/internal/usecase Ping
type UseCase struct {
	Ping
}

//go:generate options-gen -out-filename=usecase_options.gen.go -from-struct=Options
type Options struct {
	postgresRepo *postgres.Repo `validate:"required"`
}

func New(opts Options) *UseCase {
	return &UseCase{
		Ping: NewPingUC(opts.postgresRepo.Ping),
	}
}
