package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	maxi "github.com/nullphosphor/maxibot"
)

func main() {
	bot, err := maxi.NewBot(maxi.Settings{Token: os.Getenv("MAX_BOT_TOKEN")})
	if err != nil {
		log.Fatal(err)
	}
	secret := os.Getenv("MAX_WEBHOOK_SECRET")
	endpoint := os.Getenv("MAX_WEBHOOK_URL")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	switch os.Getenv("WEBHOOK_ACTION") {
	case "subscribe":
		if err := bot.Subscribe(ctx, endpoint, secret, maxi.MessageCreated); err != nil {
			log.Fatal(err)
		}
		return
	case "unsubscribe":
		if err := bot.Unsubscribe(ctx, endpoint); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := bot.Handle("/ping", func(c maxi.Context) error { return c.Send("pong") }); err != nil {
		log.Fatal(err)
	}
	hook, err := bot.Webhook(secret)
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/max", hook)
	server := http.Server{Addr: "127.0.0.1:8080", Handler: mux, ReadTimeout: 5 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: time.Minute}
	log.Fatal(server.ListenAndServe())
}
