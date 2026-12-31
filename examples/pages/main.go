// Command pages edits a single message as the user navigates a small guide.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strconv"

	maxi "github.com/nullphosphor/maxibot"
)

var pages = []string{
	"1 / 3 · Отправьте /pages, чтобы снова открыть подсказки.",
	"2 / 3 · Кнопки со стрелками меняют текст этого сообщения.",
	"3 / 3 · Нажмите «Закрыть», чтобы убрать кнопки.",
}

func page(index int) maxi.NewMessageBody {
	row := maxi.Row()
	if index > 0 {
		row = append(row, maxi.CallbackButton("←", "page:"+strconv.Itoa(index-1)))
	}
	row = append(row, maxi.CallbackButton("Закрыть", "page:close"))
	if index+1 < len(pages) {
		row = append(row, maxi.CallbackButton("→", "page:"+strconv.Itoa(index+1)))
	}
	return maxi.Text(pages[index], maxi.Keyboard(row))
}

func navigate(c maxi.Context) error {
	index, err := strconv.Atoi(c.CallbackData())
	if err != nil || index < 0 || index >= len(pages) {
		return c.Answer("Страница недоступна")
	}
	return c.AnswerWithMessage(page(index), "")
}

func main() {
	bot, err := maxi.NewBot(maxi.Settings{Token: os.Getenv("MAX_BOT_TOKEN")})
	check(err)
	private := bot.Group(maxi.Only(maxi.Private))
	check(private.Handle("/pages", func(c maxi.Context) error {
		_, err := c.SendBody(page(0))
		return err
	}))
	check(private.OnCallbackPrefix("page:", navigate))
	check(private.OnCallback("page:close", func(c maxi.Context) error {
		body := maxi.Text("Подсказки закрыты. Открыть снова — /pages.")
		body.Attachments = []maxi.Attachment{}
		return c.AnswerWithMessage(body, "")
	}))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	for update, err := range bot.Updates(ctx) {
		check(err)
		if err := bot.Dispatch(ctx, update); err != nil {
			log.Printf("handler failed (%T)", err)
		}
	}
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
