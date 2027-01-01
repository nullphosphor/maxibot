package main

import (
	"context"
	"fmt"
	"log"

	maxi "github.com/nullphosphor/maxibot"
)

func main() {
	ctx := context.Background()
	b, err := maxi.NewFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	botInfo, err := b.GetMe(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Bot %s (ID %d)\n", botInfo.FirstName, botInfo.UserID)
}
