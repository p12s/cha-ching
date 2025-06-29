package tg

import (
	"context"
	"fmt"

	"github.com/mymmrac/telego"
)

var _ Messager = (*Message)(nil)

type Messager interface {
	SendMessage(c context.Context, message string, chatID int64) error
}

type Message struct {
	client *Client
}

func NewTgMessage(client *Client) *Message {
	return &Message{client: client}
}

func (m *Message) SendMessage(c context.Context, message string, chatID int64) error {
	params := &telego.SendMessageParams{
		ChatID: telego.ChatID{
			ID: chatID,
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

	_, err := m.client.bot.SendMessage(c, params)
	if err != nil {
		return fmt.Errorf("send message: %v", err)
	}

	return nil
}
