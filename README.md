# maxibot

Build bots for [MAX](https://dev.max.ru/) in Go. Test conversations offline.

[Guide](docs/guide.md) · [Examples](examples/) · [Go reference](https://pkg.go.dev/github.com/nullphosphor/maxibot) · [Русский](QUICKSTART.ru.md)

## Quick start

In a Go 1.25+ module, install maxibot and save the example as `main.go`.

```sh
go get github.com/nullphosphor/maxibot@latest
```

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

Set `MAX_BOT_TOKEN` in your shell and run `go run .` with webhooks disabled.
Send `/ping` in a private chat. The bot replies `pong`.

[Setup](README.en.md#first-bot) · [Try without a token](README.en.md#try-it-without-a-token) · [Buttons](examples/menu/main.go) · [Forms](examples/showcase/plan.go)

---

[MIT](LICENSE) · [Changelog](CHANGELOG.md) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md)
