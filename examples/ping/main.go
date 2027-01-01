package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	maxi "github.com/nullphosphor/maxibot"
)

func main() {
	bot, err := maxi.NewFromEnv()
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
	if err := bot.Start(ctx); err != nil {
		log.Fatal(err)
	}
}

func logCommand(next maxi.HandlerFunc) maxi.HandlerFunc {
	return func(c maxi.Context) error {
		log.Print("Handling /ping")
		return next(c)
	}
}
