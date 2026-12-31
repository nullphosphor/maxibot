// Command chat reports group statistics without changing membership or settings.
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
	if err := bot.Handle("/chat", info); err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	for update, err := range bot.Updates(ctx) {
		if err != nil {
			log.Fatal(err)
		}
		if err := bot.Dispatch(ctx, update); err != nil {
			log.Printf("command failed (%T)", err)
		}
	}
}

func info(c maxi.Context) error {
	if maxi.Private(c) {
		return c.Send("Отправьте /chat в группе.")
	}
	chat, err := c.Chat()
	if err != nil {
		return err
	}
	title := "Чат"
	if chat.Title != nil {
		title = *chat.Title
	}
	return c.Send(fmt.Sprintf("%s · участников %d", title, chat.ParticipantsCount))
}
