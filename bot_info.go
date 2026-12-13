package maxibot

import (
	"context"
	"fmt"
	"net/http"
)

// BotInfo represents information about a MAX bot.
type BotInfo struct {
	UserID           int64        `json:"user_id"`
	FirstName        string       `json:"first_name"`
	LastName         *string      `json:"last_name"`
	Username         *string      `json:"username"`
	IsBot            bool         `json:"is_bot"`
	LastActivityTime *int64       `json:"last_activity_time"`
	Description      *string      `json:"description"`
	AvatarURL        *string      `json:"avatar_url"`
	FullAvatarURL    *string      `json:"full_avatar_url"`
	Commands         []BotCommand `json:"commands"`
}

// BotCommand represents a command displayed in the bot's command menu.
type BotCommand struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

// GetMe returns information about your bot.
func (b *Bot) GetMe(ctx context.Context) (*BotInfo, error) {
	var response BotInfo

	if err := b.request(ctx, http.MethodGet, "/me", nil, nil, &response); err != nil {
		return nil, fmt.Errorf("maxibot: execute GetMe: %w", err)
	}

	return &response, nil
}
