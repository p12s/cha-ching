package telegram

import (
	"context"
	"fmt"
	"strconv"

	"github.com/mymmrac/telego"

	"github.com/p12s/cha-ching/internal/config"
)

type TelegramService struct {
	bot    *telego.Bot
	chatID int64
}

func NewTelegramService(cfg config.Config) (*TelegramService, error) {
	bot, err := telego.NewBot(cfg.TGBot.Token)
	if err != nil {
		return nil, fmt.Errorf("failed to create telegram bot: %w", err)
	}

	chatID, err := strconv.ParseInt(cfg.TGChat.ID, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("failed to parse chat ID: %w", err)
	}

	return &TelegramService{
		bot:    bot,
		chatID: chatID,
	}, nil
}

func (t *TelegramService) SendMessage(message string) error {
	params := &telego.SendMessageParams{
		ChatID:    telego.ChatID{ID: t.chatID},
		Text:      message,
		ParseMode: telego.ModeHTML,
	}

	_, err := t.bot.SendMessage(context.Background(), params)
	if err != nil {
		return fmt.Errorf("failed to send telegram message: %w", err)
	}

	return nil
}
