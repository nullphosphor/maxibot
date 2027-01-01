// Run from the repository root with go run ./examples/showcase.
package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	maxi "github.com/nullphosphor/maxibot"
)

func main() {
	token, app, err := config(".env")
	if err != nil {
		log.Fatal(err)
	}
	settings := maxi.Settings{Token: token, Store: maxi.NewMemoryStore(10 * time.Minute)}
	if path := os.Getenv("MAX_CA_FILE"); path != "" {
		pem, err := os.ReadFile(path)
		if err != nil {
			log.Fatal("Не удалось прочитать сертификат MAX_CA_FILE")
		}
		settings.Client, err = maxi.NewMAXHTTPClient(pem)
		if err != nil {
			log.Fatal(err)
		}
	}
	if raw := os.Getenv("MAX_REDIS_URL"); raw != "" {
		client, err := configureRedis(&settings, raw, os.Getenv("MAX_REDIS_PREFIX"))
		if err != nil {
			log.Fatal(err)
		}
		defer client.Close()
	}
	bot, err := maxi.NewBot(settings)
	if err != nil {
		log.Fatal(err)
	}
	if err = register(bot, app); err != nil {
		log.Fatal(err)
	}
	if err := comments(bot, os.Getenv("MAX_CHANNEL_ID"), os.Getenv("MAX_TEST_USER_ID")); err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if mode := os.Getenv("MAX_WEBHOOK_MODE"); mode != "" {
		if err := webhook(ctx, bot, mode); err != nil {
			log.Fatal(err)
		}
		return
	}
	log.Print("Начинаю опрос MAX (GET /updates). Отправьте /start в личный чат.")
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
	log.Printf("%s — %s", stage, diagnosis(err))
}

func diagnosis(err error) string {
	var api *maxi.Error
	var unknown x509.UnknownAuthorityError
	var invalid x509.CertificateInvalidError
	var hostname x509.HostnameError
	var tlsErr *tls.CertificateVerificationError
	var dns *net.DNSError
	var network net.Error
	var syntax *json.SyntaxError
	var mismatch *json.UnmarshalTypeError
	switch {
	case errors.As(err, &api):
		detail := fmt.Sprintf("HTTP %d", api.StatusCode)
		if api.Code != "" {
			detail += fmt.Sprintf(", код %q", api.Code)
		}
		return detail
	case errors.As(err, &unknown):
		return "TLS — неизвестный центр сертификации. Проверьте цепочку сертификатов и MAX_CA_FILE"
	case errors.As(err, &hostname):
		return "TLS — имя сервера не совпадает с сертификатом"
	case errors.As(err, &invalid) && invalid.Reason == x509.Expired:
		return "TLS — сертификат вне срока действия. Проверьте системные часы"
	case errors.As(err, &tlsErr):
		return "TLS — сертификат сервера не прошёл проверку"
	case errors.As(err, &dns):
		return "DNS — не удалось определить адрес сервера"
	case errors.Is(err, syscall.ECONNREFUSED):
		return "Сервер отклонил соединение"
	case errors.Is(err, syscall.ECONNRESET):
		return "Соединение сброшено"
	case errors.As(err, &network) && network.Timeout():
		return "Истекло время ожидания ответа"
	case errors.As(err, &mismatch):
		return fmt.Sprintf("JSON — поле %q несовместимо с типом %v", mismatch.Field, mismatch.Type)
	case errors.As(err, &syntax):
		return fmt.Sprintf("Некорректный JSON в ответе, позиция %d", syntax.Offset)
	case errors.Is(err, io.ErrUnexpectedEOF):
		return "Ответ оборвался до завершения чтения"
	case errors.Is(err, io.EOF):
		return "Соединение закрыто без ответа (EOF)"
	case errors.Is(err, maxi.ErrMissingUpdates):
		return "В ответе GET /updates отсутствует массив updates"
	}
	for errors.Unwrap(err) != nil {
		err = errors.Unwrap(err)
	}
	return fmt.Sprintf("Причина %T. Проверьте сеть через go run ./examples/diagnose", err)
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
