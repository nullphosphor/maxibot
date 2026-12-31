# maxibot

Библиотека для ботов MAX на Go 1.25+. Во время работы использует только стандартную библиотеку Go.

## Первый запуск

Получите токен на [платформе MAX](https://dev.max.ru/). Для запуска через Long Polling отключите вебхуки этого бота. В Bash введите токен скрыто.

~~~bash
git clone https://github.com/nullphosphor/maxibot.git
cd maxibot
read -rs -p 'MAX token: ' MAX_BOT_TOKEN
export MAX_BOT_TOKEN
go run ./examples/menu
~~~

Откройте диалог с ботом. Напишите `/start`, нажмите «Проверить связь» и отправьте `/echo привет`. Бот покажет уведомление и отправит ответ с цитатой. Для остановки нажмите Ctrl+C. Примеры читают переменные окружения напрямую. Файл .env автоматически не загружается.

## Подключение к своему проекту

~~~bash
go mod init example.com/mybot
go get github.com/nullphosphor/maxibot
~~~

Сохраните код в main.go и запустите `go run .` с заданным MAX_BOT_TOKEN.

~~~go
package main

import (
    "context"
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
    if err := bot.Handle("/ping", func(c maxi.Context) error {
        return c.Send("pong")
    }); err != nil {
        log.Fatal(err)
    }
    ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
    defer stop()
    if err := bot.Start(ctx); err != nil {
        log.Fatal(err)
    }
}
~~~

## Выбор обработчика

| Задача | Метод |
| --- | --- |
| Запуск диалога через кнопку MAX | `bot.On(maxi.BotStarted, handler)` |
| Команда с аргументами | `bot.Handle("/echo", handler)` и `c.Args()` |
| Остальные новые сообщения пользователей | `bot.On(maxi.MessageCreated, handler)` |
| Кнопка с точным значением payload | `bot.OnCallback("ping", handler)` |
| Остальные нажатия | `bot.On(maxi.MessageCallback, handler)` |
| Произвольное событие | `bot.On("user_added", handler)` и `c.Update().Raw` |

На одно событие вызывается максимум один обработчик. Команда или кнопка имеет приоритет перед общим обработчиком. У события может отсутствовать сообщение. Проверяйте `c.Message()` и `c.Sender()` на nil. Для кнопки Sender возвращает нажавшего пользователя. Проверяйте права этого пользователя перед выполнением действий.

Подключайте `bot.Use` до регистрации обработчиков. По умолчанию ошибка обработчика останавливает Start. В [примере меню](examples/menu/main.go) middleware обрабатывает ошибки и позволяет продолжить опрос. Для собственного хранения marker используйте GetUpdates и сохраняйте marker после успешной обработки всей страницы.

## Отправка файлов

Внутри обработчика можно загрузить файл и отправить его с подписью.

~~~go
func sendPhoto(c maxi.Context) error {
    file, err := os.Open("photo.jpg")
    if err != nil { return err }
    defer file.Close()
    info, err := file.Stat()
    if err != nil { return err }
    photo, err := c.Bot().Upload(c.Context(), "image", info.Name(), file, info.Size())
    if err != nil { return err }
    _, err = c.SendBody(maxi.Text("Фото", photo))
    return err
}
~~~

Upload принимает image, file, video и audio. Для больших файлов настройте тайм-аут `Settings.Client`. Обработка на стороне MAX может занять время. Если API вернул `attachment.not.ready`, повторите отправку с тем же вложением после паузы. При сетевом сбое повторная отправка может создать дубликат.

## Вебхуки

1. Остановите опрос. Задайте MAX_BOT_TOKEN, MAX_WEBHOOK_URL с публичным HTTPS-адресом пути /max и отдельный MAX_WEBHOOK_SECRET. Подойдёт результат `openssl rand -hex 32`. Храните секрет вне Git.
2. Запустите `go run ./examples/webhook`. Настройте HTTPS-прокси на 127.0.0.1:8080/max с передачей заголовка X-Max-Bot-Api-Secret.
3. В другом терминале с теми же переменными выполните `WEBHOOK_ACTION=subscribe go run ./examples/webhook`. Проверьте команду /ping.
4. Для возврата к опросу выполните `WEBHOOK_ACTION=unsubscribe go run ./examples/webhook`.

Обработчики могут выполняться параллельно. Защитите общее состояние и учитывайте повторную доставку. Лимит тела запроса составляет 1 МиБ. При ошибке обработчика сервер отвечает HTTP 500. Подробности ошибок логируйте в middleware без токенов и содержимого личных сообщений.

[Документация API MAX](https://dev.max.ru/docs-api) · [Настройка TLS](README.md#tls-certificates) · [Все примеры](examples)
