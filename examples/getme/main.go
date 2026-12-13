package main

import (
	"context"
	"log"
	"os"

	"github.com/k0kubun/pp/v3"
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

	pp.Println(botInfo)
}
