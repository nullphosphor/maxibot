// Run from the repository root with go run ./examples/showcase.
package main

import (
	"bufio"
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"strings"
	"time"

	maxi "github.com/nullphosphor/maxibot"
)

func main() {
	token, app, err := config(".env")
	if err != nil {
		log.Fatal(err)
	}
	bot, err := maxi.NewBot(maxi.Settings{Token: token, Store: maxi.NewMemoryStore(10 * time.Minute)})
	if err != nil {
		log.Fatal(err)
	}
	if err = register(bot, app); err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	log.Print("Showcase запущен. Отправьте /start в личный чат.")
	for u, err := range bot.Updates(ctx) {
		if err != nil {
			report("Опрос остановлен", err)
			os.Exit(1)
		}
		if err := bot.Dispatch(ctx, u); err != nil {
			report("Ошибка обработчика", err)
			if ctx.Err() == nil && u.UpdateType == maxi.MessageCreated && u.Message != nil && u.Message.Recipient.ChatType == maxi.ChatTypeDialog {
				if err := bot.NewContext(ctx, u).Send("Не удалось завершить команду. Проверьте журнал бота."); err != nil {
					report("Ошибка ответа", err)
				}
			}
		}
	}
}

// Avoid printing tokens, message bodies or signed upload URLs.
func report(stage string, err error) {
	var api *maxi.Error
	if errors.As(err, &api) {
		log.Printf("%s, HTTP %d, код %s", stage, api.StatusCode, api.Code)
		return
	}
	log.Printf("%s (%T)", stage, err)
}

// Read only the two supported keys. Environment variables take precedence.
func config(path string) (string, string, error) {
	token, app := os.Getenv("MAX_BOT_TOKEN"), os.Getenv("MAX_APP")
	f, err := os.Open(path)
	if err == nil {
		defer f.Close()
		s := bufio.NewScanner(f)
		for s.Scan() {
			k, v, ok := strings.Cut(s.Text(), "=")
			if !ok {
				continue
			}
			v = strings.Trim(strings.TrimSpace(v), "'\"")
			switch strings.TrimSpace(k) {
			case "MAX_BOT_TOKEN":
				if token == "" {
					token = v
				}
			case "MAX_APP":
				if app == "" {
					app = v
				}
			}
		}
		if s.Err() != nil {
			return "", "", errors.New("не удалось прочитать .env")
		}
	} else if !os.IsNotExist(err) {
		return "", "", err
	}
	if strings.TrimSpace(token) == "" {
		return "", "", errors.New("задайте MAX_BOT_TOKEN в окружении или в .env")
	}
	return token, app, nil
}
