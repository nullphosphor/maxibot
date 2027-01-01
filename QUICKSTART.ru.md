![maxibot](docs/wordmark.svg)

[![Go CI](https://github.com/nullphosphor/maxibot/actions/workflows/go.yml/badge.svg?branch=main)](https://github.com/nullphosphor/maxibot/actions/workflows/go.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/nullphosphor/maxibot.svg)](https://pkg.go.dev/github.com/nullphosphor/maxibot)
[![Go 1.25+](https://img.shields.io/badge/Go-1.25%2B-007d9c)](go.mod)
[![Release](https://img.shields.io/github/v/release/nullphosphor/maxibot?color=5755cf)](https://github.com/nullphosphor/maxibot/releases)
[![MIT](https://img.shields.io/badge/license-MIT-13866f)](LICENSE)

[English](README.md) · [Руководство](README.ru.md) · [16 примеров](examples/README.ru.md) · [Возможности](STATUS.ru.md) · [Методы API](API.md) · [Что нового](CHANGELOG.md)

**maxibot** — библиотека на Go для ботов в мессенджере MAX. Обрабатывайте команды, собирайте меню, ведите диалоги и проверяйте их без подключения к MAX. Основной пакет использует только стандартную библиотеку Go.

## Первый бот

Нужны Go 1.25+ и токен бота с [платформы MAX](https://dev.max.ru/). Если токена ещё нет, [запустите тестовый диалог](#попробовать-без-токена). Для Long Polling отключите Webhook и остановите другие экземпляры этого бота.

**1. Создайте проект.**

```bash
mkdir mybot && cd mybot
go mod init example.com/mybot
go get github.com/nullphosphor/maxibot@latest
```

**2. Сохраните [этот код](examples/quickstart/main.go) в файле `main.go`.**

```go
package main

import (
	"log"
	"os"

	maxi "github.com/nullphosphor/maxibot"
)

func main() {
	if err := maxi.RunToken(os.Getenv("MAX_BOT_TOKEN"), maxi.Commands{
		"/start": func(c maxi.Context) error { return c.Send("Send /ping.") },
		"/ping":  func(c maxi.Context) error { return c.Send("pong") },
	}); err != nil {
		log.Fatal(err)
	}
}
```

**3. Запустите в Bash или Zsh.** Ввод токена скрыт.

```bash
printf 'MAX token: '
read -rs MAX_BOT_TOKEN
export MAX_BOT_TOKEN
go run .
```

В личном чате с ботом отправьте `/start`, затем `/ping`. Бот ответит `pong`. Для остановки нажмите Ctrl+C.

Если токен уже есть в переменной Go, используйте `maxi.RunToken(token, commands)`. Для кнопок и других обработчиков создайте бота через `maxi.New(token)`, зарегистрируйте обработчики и вызовите `bot.Run()`. Для своего контекста используйте `bot.Start(ctx)` вместо `bot.Run()`.

<details>
<summary>Запуск в PowerShell</summary>

```powershell
$env:MAX_BOT_TOKEN = [System.Net.NetworkCredential]::new('', (Read-Host 'MAX token' -AsSecureString)).Password
go run .
```

</details>

## Попробовать без токена

В отдельном каталоге запустите два теста из репозитория. Первый нажимает кнопки и проверяет ввод в форме, второй изменяет и удаляет сообщение. Ожидаемый результат — `PASS`.

```bash
git clone https://github.com/nullphosphor/maxibot.git
cd maxibot
go test -v ./examples/showcase -run '^TestOffline'
```

[Как написать свой тест](maxibottest/README.ru.md) · [Код этих сценариев](examples/showcase/offline_test.go)

[Группы и Webhook](examples/chat/main_test.go) · [Лимит запросов и защита от дублей](RELIABILITY.ru.md#лимит-запросов-и-повторная-доставка)

## Что хотите сделать?

| Задача | С чего начать | Что проверить |
| --- | --- | --- |
| Собрать меню | [menu](examples/menu/main.go) | Нажмите «Проверить связь», затем отправьте `/echo привет` |
| Сделать анкету | [Форма с проверкой ввода](examples/showcase/plan.go) | В showcase отправьте `/plan`, затем `Go`, `0` и `15` |
| Сохранить состояние | [dialog](examples/dialog/main.go) · [Redis](README.ru.md#redis) | Ответьте на вопрос, измените ответ или выйдите через `/cancel` |
| Отправить файл | [rich](examples/rich/main.go) | Введите `/file` и получите `commands.txt` |
| Управлять сообщением | [pages](examples/pages/main.go) | Откройте `/pages` и листайте одно сообщение |
| Обработать несколько диалогов | [workers](examples/workers/main.go) · [Надёжность](RELIABILITY.ru.md) | Проверьте `/ping` из двух чатов |
| Принимать события по HTTPS | [webhook](examples/webhook/main.go) | Настройте секрет и подписку по [инструкции](README.ru.md#вебхуки) |

**Несколько сценариев в одном боте** — [showcase](examples/showcase/README.ru.md). В корне клонированного репозитория выполните `go run ./examples/showcase` и отправьте `/start`. Только этот пример дополнительно читает токен из локального `.env`.

## Если бот не отвечает

- **Ошибка TLS.** Из корня репозитория запустите `go run ./examples/diagnose`. Если система не доверяет издателю MAX, проверьте [настройку сертификата](README.ru.md#диагностика-сети-и-tls). Не отключайте проверку TLS.
- **HTTP 401.** Для diagnose это ожидаемый ответ без токена. Для самого бота проверьте `MAX_BOT_TOKEN` в терминале запуска.
- **Команды не приходят.** Проверьте, что у бота один получатель событий. Для Long Polling снимите подписку Webhook.
- **Обработчик вернул ошибку.** `RunToken` завершает опрос. Для обработки ошибок отдельных команд смотрите [пример с middleware](examples/menu/main.go).

## Проект

В ветке 1.x сохраняем совместимость публичного Go API. [Релиз v1.0.0 и ограничения](RELEASE.ru.md) · [История версий](CHANGELOG.md)

[Как предложить изменение](CONTRIBUTING.ru.md) · [Безопасность](SECURITY.ru.md) · [MIT License](LICENSE) · [Документация MAX](https://dev.max.ru/docs-api/)
