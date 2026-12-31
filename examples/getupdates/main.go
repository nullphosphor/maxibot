package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	maxi "github.com/nullphosphor/maxibot"
)

func main() {
	bot, err := maxi.NewBot(maxi.Settings{Token: os.Getenv("MAX_BOT_TOKEN")})
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	page, err := bot.GetUpdates(ctx, maxi.GetUpdatesOptions{Types: []string{"message_created"}})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Received %d updates\n", len(page.Updates))
	for _, update := range page.Updates {
		if msg := update.Message; msg != nil && msg.Body != nil && msg.Body.Text != nil {
			fmt.Println(*msg.Body.Text)
		}
	}
}
