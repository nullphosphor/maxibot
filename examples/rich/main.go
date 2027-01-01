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
	bot, err := maxi.NewFromEnv()
	check(err)
	check(register(bot))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	for update, err := range bot.Updates(ctx) {
		check(err)
		if err := bot.Dispatch(ctx, update); err != nil {
			log.Printf("command failed (%T)", err)
		}
	}
}

func register(bot *maxi.Bot) error {
	if err := bot.Handle("/start", menu); err != nil {
		return err
	}
	if err := bot.On(maxi.BotStarted, menu); err != nil {
		return err
	}
	for name, action := range map[string]maxi.HandlerFunc{"help": help, "file": file} {
		if err := bot.Handle("/"+name, action); err != nil {
			return err
		}
		if err := bot.OnCallback(name, func(c maxi.Context) error {
			if err := c.Answer("Принято"); err != nil {
				return err
			}
			return action(c)
		}); err != nil {
			return err
		}
	}
	return bot.OnCallback("ok", func(c maxi.Context) error { return c.Answer("Готово") })
}

func help(c maxi.Context) error {
	return c.SendMarkdown("**Команды**\n/start — меню\n/file — памятка")
}

func file(c maxi.Context) error {
	const content = "maxibot\n/start — меню\n/help — помощь\n"
	return c.SendUpload("file", "commands.txt", strings.NewReader(content), int64(len(content)), "Список команд")
}

func menu(c maxi.Context) error {
	keyboard, err := maxi.NewKeyboard(
		maxi.Row(maxi.CallbackButton("Помощь", "help"), maxi.CallbackButton("Файл", "file")),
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
