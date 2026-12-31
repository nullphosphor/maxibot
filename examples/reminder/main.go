// Command reminder schedules a private reminder one hour after /remind.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strings"
	"time"

	maxi "github.com/nullphosphor/maxibot"
)

func main() {
	bot, err := maxi.NewBot(maxi.Settings{Token: os.Getenv("MAX_BOT_TOKEN")})
	if err != nil {
		log.Fatal(err)
	}
	private := bot.Group(maxi.Only(maxi.Private), maxi.RateLimit(1, time.Second))
	if err := private.Handle("/remind", remind); err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	for u, err := range bot.Updates(ctx) {
		if err != nil {
			log.Fatal(err)
		}
		if err := bot.Dispatch(ctx, u); err != nil {
			log.Printf("reminder failed (%T)", err)
		}
	}
}

func remind(c maxi.Context) error {
	text := strings.TrimSpace(strings.TrimPrefix(c.Text(), "/remind"))
	if text == "" {
		return c.Send("Пример команды /remind проверить почту")
	}
	_, err := c.Schedule(time.Now().Add(time.Hour), maxi.Text(text))
	if err != nil {
		return err
	}
	return c.Send("Напоминание запланировано через час.")
}
