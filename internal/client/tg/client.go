package tg

import (
	"fmt"
	"github.com/mymmrac/telego"

	"github.com/p12s/cha-ching/internal/config"
)

type Client struct {
	bot *telego.Bot
}

func NewClient(cfg config.Tg) (*Client, error) {
	bot, err := telego.NewBot(cfg.BotToken)
	if err != nil {
		return nil, fmt.Errorf("tg client, new bot: %v", err)
	}

	return &Client{
		bot: bot,
	}, nil
}
