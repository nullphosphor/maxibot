package maxibot

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"os"
	"slices"
	"time"
)

//go:embed russian_trusted_root_ca.pem
var bundledRoot []byte

// HTTPClientFromEnv creates a dedicated client for MAX. By default it uses
// system roots. Set MAX_USE_BUNDLED_CA=1 or MAX_CA_FILE to explicitly add
// the pinned Russian Trusted Root CA. No global settings are changed.
func HTTPClientFromEnv() (*http.Client, error) {
	path, mode := os.Getenv("MAX_CA_FILE"), os.Getenv("MAX_USE_BUNDLED_CA")
	switch mode {
	case "", "0":
	case "1":
		if path != "" {
			return nil, errors.New("maxibot: choose either MAX_CA_FILE or MAX_USE_BUNDLED_CA=1")
		}
		return NewMAXHTTPClient(bundledRoot)
	default:
		return nil, errors.New("maxibot: MAX_USE_BUNDLED_CA must be 0 or 1")
	}
	if path == "" {
		return &http.Client{Timeout: time.Minute}, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("maxibot: read MAX_CA_FILE: %w", err)
	}
	return NewMAXHTTPClient(data)
}

// NewFromEnv reads MAX_BOT_TOKEN and the TLS settings of HTTPClientFromEnv.
// It does not read .env files. Use NewBot for explicit configuration.
func NewFromEnv() (*Bot, error) {
	client, err := HTTPClientFromEnv()
	if err != nil {
		return nil, err
	}
	bot, err := NewBot(Settings{Token: os.Getenv("MAX_BOT_TOKEN"), Client: client})
	if errors.Is(err, ErrMissingToken) {
		return nil, fmt.Errorf("set MAX_BOT_TOKEN: %w", err)
	}
	return bot, err
}

// Commands maps slash commands such as "/ping" to their handlers.
type Commands map[string]HandlerFunc

// Run configures a bot with NewFromEnv and starts sequential long polling.
// Cancellation stops it cleanly. The first handler or terminal polling error
// stops Run. Use NewFromEnv and Bot.Start for richer routing.
func Run(ctx context.Context, commands Commands) error {
	if len(commands) == 0 {
		return errors.New("maxibot: Run requires at least one command")
	}
	bot, err := NewFromEnv()
	if err != nil {
		return err
	}
	return bot.runCommands(ctx, commands)
}

func (bot *Bot) runCommands(ctx context.Context, commands Commands) error {
	for _, name := range slices.Sorted(maps.Keys(commands)) {
		if err := bot.Handle(name, commands[name]); err != nil {
			return fmt.Errorf("maxibot: register %q: %w", name, err)
		}
	}
	return bot.Start(ctx)
}
