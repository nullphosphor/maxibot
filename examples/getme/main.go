package main

import (
	"context"
	"fmt"
	"log"
	"os"

	maxi "github.com/nullphosphor/maxibot"
)

func main() {
	ctx := context.Background()
	b, err := maxi.NewBot(maxi.Settings{
		Token: os.Getenv("MAX_BOT_TOKEN"),
	})
	if err != nil {
		log.Fatal(err)
	}

	botInfo, err := b.GetMe(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Bot %s (ID %d)\n", botInfo.FirstName, botInfo.UserID)
}
