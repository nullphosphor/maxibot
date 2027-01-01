# maxibot

A Go framework for [MAX Messenger](https://dev.max.ru/) bots. Build menus, collect answers in forms and test conversations offline.

[Setup](README.en.md) · [Guide](docs/guide.md) · [Examples](examples/) · [Go reference](https://pkg.go.dev/github.com/nullphosphor/maxibot) · [Русский](QUICKSTART.ru.md)

## First bot

Use Go 1.25+ and a [MAX bot token](https://dev.max.ru/). [Try it without a token](#offline-tests) if you prefer.

```sh
mkdir mybot && cd mybot
go mod init example.com/mybot
go get github.com/nullphosphor/maxibot@latest
```

Save this as [main.go](examples/quickstart/main.go).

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

[Set `MAX_BOT_TOKEN`](README.en.md#first-bot) and run `go run .`. Disable webhooks and stop other pollers for this token first. Send `/ping` in a private chat to get `pong`.

## Offline tests

Run the demo conversations locally. The tests click buttons, check form validation and verify message edits without contacting MAX.

```sh
git clone https://github.com/nullphosphor/maxibot.git
cd maxibot
go test -v ./examples/showcase -run '^TestOffline'
```

[Read the tests](examples/showcase/offline_test.go) · [Test your own bot](maxibottest/)

## Examples

| Task | Source |
| --- | --- |
| Handle button clicks | [Menu](examples/menu/main.go) |
| Collect and validate answers | [Form](examples/showcase/plan.go) |
| Process conversations in parallel | [Workers](examples/workers/main.go) |
| Receive events over HTTPS | [Webhook](examples/webhook/main.go) |

---

[Releases](https://github.com/nullphosphor/maxibot/releases) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [MIT](LICENSE)
