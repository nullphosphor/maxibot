![maxibot](docs/wordmark.svg)

[![Go CI](https://github.com/nullphosphor/maxibot/actions/workflows/go.yml/badge.svg?branch=main)](https://github.com/nullphosphor/maxibot/actions/workflows/go.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/nullphosphor/maxibot.svg)](https://pkg.go.dev/github.com/nullphosphor/maxibot)
[![Go 1.25+](https://img.shields.io/badge/Go-1.25%2B-007d9c)](go.mod)
[![Release](https://img.shields.io/github/v/release/nullphosphor/maxibot?color=5755cf)](https://github.com/nullphosphor/maxibot/releases)
[![MIT](https://img.shields.io/badge/license-MIT-13866f)](LICENSE)

[Русский](README.md) · [Developer guide](docs/guide.md) · [Examples](examples/) · [API index](API.md) · [Changelog](CHANGELOG.md)

**maxibot** is a Go framework for bots on MAX Messenger. Route commands, build keyboards, collect answers in multi-step forms and test conversations offline. The core package uses only the Go standard library.

## First bot

Use Go 1.25+ and a bot token from the [MAX developer platform](https://dev.max.ru/). For long polling, remove any webhook subscription and stop other consumers of the same bot. You can also [try the offline tests](#try-it-without-a-token).

Create a module and install maxibot.

```bash
mkdir mybot && cd mybot
go mod init example.com/mybot
go get github.com/nullphosphor/maxibot@latest
```

Save [this example](examples/quickstart/main.go) as `main.go`. It answers /start in Russian and replies to /ping with pong.

```go
package main

import (
	"log"
	"os"

	maxi "github.com/nullphosphor/maxibot"
)

func main() {
	if err := maxi.RunToken(os.Getenv("MAX_BOT_TOKEN"), maxi.Commands{
		"/start": func(c maxi.Context) error { return c.Send("Привет! Отправьте /ping.") },
		"/ping":  func(c maxi.Context) error { return c.Send("pong") },
	}); err != nil {
		log.Fatal(err)
	}
}
```

Run the following in Bash. The token is read without echoing it.

```bash
printf 'MAX token: '
read -rs MAX_BOT_TOKEN
export MAX_BOT_TOKEN
go run .
```

Send `/ping` in a private chat. Expect `pong`. Press Ctrl+C to stop. RunToken returns the first handler or terminal polling error. For custom routes, create a bot with `maxi.New(token)`, register handlers and call `bot.Run()`. Use `bot.Start(ctx)` for caller-controlled cancellation.

## Try it without a token

```bash
git clone https://github.com/nullphosphor/maxibot.git
cd maxibot
go test -v ./examples/showcase -run '^TestOffline'
```

The tests exercise callbacks, form validation, edits and deletion. See the [complete offline test](maxibottest/example_test.go).

See the [group webhook test](examples/chat/main_test.go). Use Bot.SetRequestLimit for API pacing and register Deduplicate via Bot.Pre for a bounded, in-memory replay window.

## Choose an example

| Task | Source | Try |
| --- | --- | --- |
| Buttons and callbacks | [Menu](examples/menu/main.go) | /start and /echo |
| Forms and state | [Form](examples/showcase/plan.go) · [Dialog](examples/dialog/main.go) | /plan in showcase, /start in dialog |
| Media and formatting | [Rich messages](examples/rich/main.go) | /file |
| Pagination | [Pages](examples/pages/main.go) | /pages |
| Parallel polling | [Workers](examples/workers/main.go) | /ping from two accounts |
| HTTPS delivery | [Webhook](examples/webhook/main.go) | [Subscription setup](docs/guide.md#webhooks) |

For an interactive demo run `go run ./examples/showcase` from the cloned repository. Only showcase also reads a local .env file.

## TLS certificates

Run `go run ./examples/diagnose` from the repository root. HTTP 401 is expected for this unauthenticated probe. If the bot itself returns 401, check MAX_BOT_TOKEN. For an unknown issuer see the [TLS guide](docs/guide.md#tls-certificates).

## Project

The 1.x series maintains compatibility with the documented public Go API. Use keyed struct literals to allow for new fields. Review the [changelog](CHANGELOG.md) when upgrading.

[Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [MIT License](LICENSE) · [MAX API](https://dev.max.ru/docs-api/)
