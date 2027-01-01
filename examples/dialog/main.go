// The dialog runs in private chats. Start with /start or leave with /cancel.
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
	client, err := maxi.HTTPClientFromEnv()
	check(err)
	bot, err := maxi.NewBot(maxi.Settings{
		Client: client,
		Token:  os.Getenv("MAX_BOT_TOKEN"),
		Store:  maxi.NewMemoryStore(15 * time.Minute),
	})
	check(err)
	register(bot)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	check(bot.Start(ctx))
}

func register(bot *maxi.Bot) {
	check(bot.Use(maxi.Logger(nil), maxi.Recover(func(_ maxi.Context, _ any) {
		log.Print("dialog handler panicked")
	})))
	dialog := bot.Group(maxi.Only(maxi.Private, maxi.HasText), maxi.RateLimit(5, time.Second))
	check(dialog.Handle("/start", func(c maxi.Context) error {
		if err := c.SetState("name", nil); err != nil {
			return err
		}
		return c.Send("Как вас зовут? Для выхода отправьте /cancel.")
	}))
	check(dialog.Handle("/cancel", func(c maxi.Context) error {
		if err := c.ClearState(); err != nil {
			return err
		}
		return c.Send("Диалог завершён.")
	}))
	check(dialog.OnState("name", func(c maxi.Context) error {
		name := strings.TrimSpace(c.Text())
		if len([]rune(name)) > 60 {
			return c.Send("Введите имя до 60 символов.")
		}
		if err := c.SetState("confirm", map[string]string{"name": name}); err != nil {
			return err
		}
		return c.Send("Вас зовут " + name + "? Ответьте да или нет.")
	}))
	check(dialog.OnState("confirm", confirm))
	check(dialog.On(maxi.MessageCreated, func(c maxi.Context) error { return c.Send("Начните с /start.") }))
}

func confirm(c maxi.Context) error {
	switch strings.ToLower(strings.TrimSpace(c.Text())) {
	case "нет":
		if err := c.SetState("name", nil); err != nil {
			return err
		}
		return c.Send("Введите имя ещё раз.")
	case "да":
		state, err := c.State()
		if err != nil {
			return err
		}
		if err := c.ClearState(); err != nil {
			return err
		}
		return c.Send("Приятно познакомиться, " + state.Data["name"] + "!")
	default:
		return c.Send("Ответьте да или нет.")
	}
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
