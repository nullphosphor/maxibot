package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strings"

	maxi "github.com/nullphosphor/maxibot"
)

func main() {
	bot, err := maxi.NewBot(maxi.Settings{Token: os.Getenv("MAX_BOT_TOKEN")})
	check(err)
	check(bot.Use(logErrors))
	check(bot.On(maxi.BotStarted, menu))
	check(bot.Handle("/start", menu))
	check(bot.Handle("/echo", func(c maxi.Context) error {
		args := c.Args()
		if len(args) == 0 {
			return c.Reply("Пример команды /echo привет")
		}
		return c.Reply(strings.Join(args, " "))
	}))
	check(bot.OnCallback("ping", func(c maxi.Context) error { return c.Answer("Понг!") }))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	check(bot.Start(ctx))
}

func menu(c maxi.Context) error {
	keyboard := maxi.Keyboard([]maxi.Button{
		maxi.CallbackButton("Проверить связь", "ping"),
		maxi.LinkButton("Исходный код", "https://github.com/nullphosphor/maxibot"),
	})
	_, err := c.SendBody(maxi.Text("Нажми кнопку или напиши /echo привет", keyboard))
	return err
}

// Keep polling after individual command failures.
func logErrors(next maxi.HandlerFunc) maxi.HandlerFunc {
	return func(c maxi.Context) error {
		if err := next(c); err != nil {
			log.Printf("handler failed (%T)", err)
		}
		return nil
	}
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
