package main

import (
	"log"
	"os"

	maxi "github.com/nullphosphor/maxibot"
)

func main() {
	if err := maxi.RunToken(os.Getenv("MAX_BOT_TOKEN"), maxi.Commands{
		"/start": func(c maxi.Context) error { return c.Send("Привет! Отправьте /ping.") },
		"/ping":  func(c maxi.Context) error { return c.Send("pong") },
	}); err != nil {
		log.Fatal(err)
	}
}
