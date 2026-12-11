package maxibot

import (
	"errors"
	"strings"
)

// Bot represents a MAX bot instance.
type Bot struct {
	token string
}

// NewBot creates a new Bot with provided settings.
func NewBot(pref Settings) (*Bot, error) {
	pref.Token = strings.TrimSpace(pref.Token)
	if pref.Token == "" {
		return nil, errors.New("maxibot: bot token is required")
	}

	bot := &Bot{
		token: pref.Token,
	}

	return bot, nil
}
