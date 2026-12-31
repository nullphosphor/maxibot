package maxibot

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"unicode/utf8"
)

// BotInfo represents information about a MAX bot.
type BotInfo struct {
	User
	Description   *string      `json:"description"`
	AvatarURL     *string      `json:"avatar_url"`
	FullAvatarURL *string      `json:"full_avatar_url"`
	Commands      []BotCommand `json:"commands"`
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

// SetCommands replaces MAX's command menu. An explicit empty slice clears it.
// This does not register or remove local handlers.
func (b *Bot) SetCommands(ctx context.Context, commands []BotCommand) ([]BotCommand, error) {
	if commands == nil || len(commands) > 32 {
		return nil, errors.New("maxibot: provide a non-nil list of at most 32 commands")
	}
	for _, cmd := range commands {
		if cmd.Name == "" || utf8.RuneCountInString(cmd.Name) > 64 || cmd.Description != nil && (*cmd.Description == "" || utf8.RuneCountInString(*cmd.Description) > 128) {
			return nil, errors.New("maxibot: invalid command name or description")
		}
	}
	var result struct {
		Commands []BotCommand `json:"commands"`
	}
	if err := b.request(ctx, http.MethodPatch, "/me/commands", nil, map[string][]BotCommand{"commands": commands}, &result); err != nil {
		return nil, err
	}
	return result.Commands, nil
}
