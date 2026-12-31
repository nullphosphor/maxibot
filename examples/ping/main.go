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

	if err := bot.Use(logCommand); err != nil {
		log.Fatal(err)
	}
	if err := bot.Handle("/ping", func(c maxi.Context) error { return c.Send("pong") }); err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	for update, err := range bot.Updates(ctx) {
		if err != nil {
			log.Fatal(err)
		}
		if err := bot.Dispatch(ctx, update); err != nil {
			log.Print(err)
		}
	}
}

func logCommand(next maxi.HandlerFunc) maxi.HandlerFunc {
	return func(c maxi.Context) error {
		log.Print("Handling /ping")
		return next(c)
	}
}
