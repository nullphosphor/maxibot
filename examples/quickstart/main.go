package main

import (
	"context"
	maxi "github.com/nullphosphor/maxibot"
	"log"
	"os"
	"os/signal"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := maxi.Run(ctx, maxi.Commands{
		"/start": func(c maxi.Context) error { return c.Send("Привет! Отправьте /ping.") },
		"/ping":  func(c maxi.Context) error { return c.Send("pong") },
	}); err != nil {
		log.Fatal(err)
	}
}
