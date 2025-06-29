package tg

import (
	"context"
	"fmt"

	"github.com/mymmrac/telego"
)

var allowedUpdates = []string{
	"message",                   // usual message
	"edited_message",            // edited message
	"channel_post",              // channel post
	"edited_channel_post",       // edited channel post
	"inline_query",              // inline query (@bot_name query)
	"chosen_inline_result",      // chosen inline result
	"callback_query",            // inline button push
	"shipping_query",            // shipping query for payments
	"pre_checkout_query",        // pre checkout query for payments
	"poll",                      // poll updates
	"poll_answer",               // poll answer
	"my_chat_member",            // bot status changes in chats
	"chat_member",               // other users status changes
	"chat_join_request",         // chat join requests
	"message_reaction",          // message reactions
	"message_reaction_count",    // message reaction count
	"chat_boost",                // chat boost
	"removed_chat_boost",        // removed chat boost
	"business_connection",       // business account connection
	"business_message",          // business message
	"edited_business_message",   // edited business message
	"deleted_business_messages", // deleted business messages
}

const timeoutInSeconds = 5

var _ Updater = (*Update)(nil)

type Updater interface {
	GetUpdates(ctx context.Context, offset int) ([]telego.Update, error)
}

type Update struct {
	client *Client
}

func NewTgUpdate(client *Client) *Update {
	return &Update{client: client}
}

// https://core.telegram.org/bots/api#getupdates
func (u *Update) GetUpdates(ctx context.Context, offset int) ([]telego.Update, error) {
	params := &telego.GetUpdatesParams{
		Offset:         offset,
		Timeout:        timeoutInSeconds,
		AllowedUpdates: allowedUpdates,
	}

	items, err := u.client.bot.GetUpdates(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("tg, get updates: %v", err)
	}

	return items, nil
}
