package usecase

import (
	"context"
	"fmt"

	"github.com/p12s/cha-ching/internal/client/tg"
	"github.com/p12s/cha-ching/internal/repository/postgres"
)

var _ Income = (*IncomeUC)(nil)

type Income interface {
	Notify(c context.Context, message string, chatID int64) error
}

type IncomeUC struct {
	incomePsqlRepo *postgres.Income
	telegram       *tg.Tg
}

func NewIncomeUC(incomePsqlRepo *postgres.Income, telegram *tg.Tg) *IncomeUC {
	return &IncomeUC{
		incomePsqlRepo: incomePsqlRepo,
		telegram:       telegram,
	}
}

func (s *IncomeUC) Notify(c context.Context, message string, chatID int64) error {
	err := s.telegram.SendMessage(c, message, chatID)
	if err != nil {
		return fmt.Errorf("notify, send message: %w", err)
	}

	return nil
}
