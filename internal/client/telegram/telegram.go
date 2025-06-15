package telegram

import (
	"context"
	"fmt"
	"strconv"

	"github.com/mymmrac/telego"

	"github.com/p12s/cha-ching/internal/config"
)

type Service struct {
	bot    *telego.Bot
	chatID int64
}

func NewService(cfg config.Config) (*Service, error) {
	bot, err := telego.NewBot(cfg.TGBot.Token)
	if err != nil {
		return nil, fmt.Errorf("failed to create telegram bot: %w", err)
	}

	chatID, err := strconv.ParseInt(cfg.TGChat.ID, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("failed to parse chat ID: %w", err)
	}

	return &Service{
		bot:    bot,
		chatID: chatID,
	}, nil
}

func (t *Service) SendMessage(message string) error {
	params := &telego.SendMessageParams{
		ChatID: telego.ChatID{
			ID: t.chatID,
		},
		Text:                 message,
		ParseMode:            "HTML",
		DisableNotification:  false,
		ProtectContent:       false,
		AllowPaidBroadcast:   false,
		MessageThreadID:      0,
		BusinessConnectionID: "",
		Entities:             nil,
		LinkPreviewOptions:   nil,
		MessageEffectID:      "",
		ReplyParameters:      nil,
		ReplyMarkup:          nil,
	}

	_, err := t.bot.SendMessage(context.Background(), params)
	if err != nil {
		return fmt.Errorf("send message: %w", err)
	}

	return nil
}
