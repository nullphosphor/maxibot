package main

import (
	"context"
	"log"
	"os"
	"strconv"
	"time"

	maxi "github.com/nullphosphor/maxibot"
)

func main() {
	bot, err := maxi.NewBot(maxi.Settings{Token: os.Getenv("MAX_BOT_TOKEN")})
	if err != nil {
		log.Fatal(err)
	}
	id, err := strconv.ParseInt(os.Getenv("MAX_CHAT_ID"), 10, 64)
	if err != nil {
		log.Fatal("Set MAX_CHAT_ID to a numeric chat ID")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	text := "Hello from maxibot!"
	_, err = bot.SendMessage(ctx, maxi.SendMessageOptions{ChatID: &id}, maxi.NewMessageBody{Text: &text})
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Message sent")
}
