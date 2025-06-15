package config

type Tg struct {
	BotToken string `env:"TG_BOT_TOKEN"`
	ChatID   string `env:"TG_CHAT_ID"`
}
