package maxibot

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"syscall"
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
	bot, err := New(os.Getenv("MAX_BOT_TOKEN"))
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
	if err := bot.registerCommands(commands); err != nil {
		return err
	}
	return bot.Start(ctx)
}

// RunToken starts a command bot with an explicit token. Like Bot.Run,
// it handles Ctrl+C and SIGTERM and returns the first terminal error.
func RunToken(token string, commands Commands) error {
	if len(commands) == 0 {
		return errors.New("maxibot: RunToken requires at least one command")
	}
	bot, err := New(token)
	if err != nil {
		return err
	}
	if err := bot.registerCommands(commands); err != nil {
		return err
	}
	return bot.Run()
}

func (bot *Bot) registerCommands(commands Commands) error {
	for _, name := range slices.Sorted(maps.Keys(commands)) {
		if err := bot.Handle(name, commands[name]); err != nil {
			return fmt.Errorf("maxibot: register %q: %w", name, err)
		}
	}
	return nil
}

// New creates a bot from an explicit token and the TLS settings of
// HTTPClientFromEnv. Use NewBot for a custom client or other settings.
func New(token string) (*Bot, error) {
	client, err := HTTPClientFromEnv()
	if err != nil {
		return nil, err
	}
	return NewBot(Settings{Token: token, Client: client})
}

// Run starts sequential long polling until interrupted (Ctrl+C or SIGTERM)
// or the first handler or terminal polling error. Use Start to supply your
// own context instead of installing process signal handlers.
func (b *Bot) Run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return b.Start(ctx)
}
