package usecase

import (
	"context"

	"github.com/p12s/cha-ching/internal/repository/postgres"
)

var _ Ping = (*PingUC)(nil)

type Ping interface {
	Pings(c context.Context) []error
}

type PingUC struct {
	pingPsqlRepo postgres.Ping
}

func NewPingUC(pingPsqlRepo postgres.Ping) *PingUC {
	return &PingUC{pingPsqlRepo}
}

func (s *PingUC) Pings(c context.Context) []error {
	var errs []error

	if err := s.pingPsqlRepo.Ping(c); err != nil {
		errs = append(errs, err)
	}

	return errs
}
