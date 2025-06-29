package usecase

import (
	"context"
	"fmt"

	"github.com/mymmrac/telego"
	"github.com/p12s/cha-ching/internal/client/tg"
)

var _ Chat = (*ChatUC)(nil)

type Chat interface {
	GetUpdates(c context.Context, offset int) ([]telego.Update, error)
}

type ChatUC struct {
	telegram *tg.Tg
}

func NewChatUC(telegram *tg.Tg) *ChatUC {
	return &ChatUC{
		telegram: telegram,
	}
}

func (s *ChatUC) GetUpdates(c context.Context, offset int) ([]telego.Update, error) {
	updates, err := s.telegram.GetUpdates(c, offset)
	if err != nil {
		return nil, fmt.Errorf("chat, get updates: %v", err)
	}

	return updates, nil
}
