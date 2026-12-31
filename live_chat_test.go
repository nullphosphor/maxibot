//go:build integration

package maxibot_test

import (
	"context"
	"os"
	"strconv"
	"testing"
	"time"

	maxi "github.com/nullphosphor/maxibot"
)

func liveSettings(t *testing.T) maxi.Settings {
	t.Helper()
	settings := maxi.Settings{Token: os.Getenv("MAX_BOT_TOKEN")}
	if path := os.Getenv("MAX_CA_FILE"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		settings.Client, err = maxi.NewMAXHTTPClient(data)
		if err != nil {
			t.Fatal(err)
		}
	}
	return settings
}

// TestLiveChat reads only the configured chat and the bot’s own membership.
func TestLiveChat(t *testing.T) {
	id, err := strconv.ParseInt(os.Getenv("MAX_CHAT_ID"), 10, 64)
	if err != nil || id == 0 || os.Getenv("MAX_BOT_TOKEN") == "" {
		t.Fatal("set MAX_BOT_TOKEN and MAX_CHAT_ID for a test group")
	}
	bot, err := maxi.NewBot(liveSettings(t))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	chat, err := bot.GetChat(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if chat.ChatID != id {
		t.Fatal("unexpected chat")
	}
	self, err := bot.GetMembership(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if !self.IsBot {
		t.Fatal("membership does not describe a bot")
	}
}

// TestLiveBot verifies the configured token without consuming any updates.
func TestLiveBot(t *testing.T) {
	bot, err := maxi.NewBot(liveSettings(t))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	me, err := bot.GetMe(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !me.IsBot || me.UserID == 0 {
		t.Fatal("expected a bot profile")
	}
	if _, err := bot.GetSubscriptions(ctx); err != nil {
		t.Fatal(err)
	}
}
