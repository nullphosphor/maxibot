// Command rich demonstrates a menu, formatted messages and a generated file.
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
	check(bot.Handle("/start", menu))
	check(bot.On(maxi.BotStarted, menu))
	check(bot.Handle("/help", func(c maxi.Context) error {
		return c.SendMarkdown("**Команды**\n/start — меню\n/file — памятка")
	}))
	check(bot.Handle("/file", func(c maxi.Context) error {
		const content = "maxibot\n/start — меню\n/help — помощь\n"
		return c.SendUpload("file", "commands.txt", strings.NewReader(content), int64(len(content)), "Список команд")
	}))
	check(bot.OnCallback("ok", func(c maxi.Context) error { return c.Answer("Готово") }))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	for update, err := range bot.Updates(ctx) {
		check(err)
		if err := bot.Dispatch(ctx, update); err != nil {
			log.Printf("command failed (%T)", err)
		}
	}
}

func menu(c maxi.Context) error {
	keyboard, err := maxi.NewKeyboard(
		maxi.Row(maxi.MessageButton("/help"), maxi.MessageButton("/file")),
		maxi.Row(maxi.ClipboardButton("Скопировать команду", "/start"), maxi.CallbackButton("Готово", "ok")),
	)
	if err != nil {
		return err
	}
	name := "друг"
	if sender := c.Sender(); sender != nil && sender.FirstName != "" {
		name = sender.FirstName
	}
	return c.SendHTML("<b>Привет, "+maxi.EscapeHTML(name)+"!</b>\nВыберите действие.", keyboard)
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
