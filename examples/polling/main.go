package main

import (
	"context"
	"fmt"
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
		fmt.Println(update.UpdateType, update.Timestamp)
	}
}
