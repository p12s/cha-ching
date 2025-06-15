package tg

import (
	"fmt"
	"strconv"

	"github.com/mymmrac/telego"

	"github.com/p12s/cha-ching/internal/config"
)

type Client struct {
	bot    *telego.Bot
	chatID int64
}

func NewClient(cfg config.Tg) (*Client, error) {
	bot, err := telego.NewBot(cfg.BotToken)
	if err != nil {
		return nil, fmt.Errorf("tg client, new bot: %v", err)
	}

	chatID, err := strconv.ParseInt(cfg.ChatID, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("tg client, parse int: %v", err)
	}

	return &Client{
		bot:    bot,
		chatID: chatID,
	}, nil
}
