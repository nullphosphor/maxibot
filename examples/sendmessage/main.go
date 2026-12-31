package main

import (
	"context"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/nullphosphor/maxibot"
)

func main() {
	bot, err := maxibot.NewBot(maxibot.Settings{Token: os.Getenv("MAX_BOT_TOKEN")})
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
	_, err = bot.SendMessage(ctx, maxibot.SendMessageOptions{ChatID: &id}, maxibot.NewMessageBody{Text: &text})
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Message sent")
}
