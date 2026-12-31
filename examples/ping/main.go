package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	maxi "github.com/nullphosphor/maxibot"
)

func main() {
	bot, err := maxi.NewBot(maxi.Settings{Token: os.Getenv("MAX_BOT_TOKEN")})
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	for update, err := range bot.Updates(ctx) {
		if err != nil {
			log.Fatal(err)
		}
		if err := ping(bot.NewContext(ctx, update)); err != nil {
			log.Print(err)
		}
	}
}

func ping(c maxi.Context) error {
	if c.Update().UpdateType != "message_created" || c.Text() != "/ping" {
		return nil
	}
	if sender := c.Sender(); sender == nil || sender.IsBot {
		return nil
	}
	return c.Send("pong")
}
