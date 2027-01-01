# maxibottest

[Home](../README.md) · [Example test](example_test.go) · [Русский](README.ru.md)

Test synchronous handlers with an in-memory MAX transport. No token, Redis or public server is required.

## First test

Install maxibot with `go get github.com/nullphosphor/maxibot@latest`. Save this as `ping_test.go` in a package named `main` and run `go test -v .`.

~~~go
package main

import (
    "testing"

    maxi "github.com/nullphosphor/maxibot"
    "github.com/nullphosphor/maxibot/maxibottest"
)

func TestPing(t *testing.T) {
    s := maxibottest.New(t)
    if err := s.Bot().Handle("/ping", func(c maxi.Context) error {
        return c.Send("pong")
    }); err != nil {
        t.Fatal(err)
    }

    s.Send("/ping")
    s.ExpectText("pong")
    s.ExpectNoMessage()
}
~~~

## Existing handlers

Use `maxibottest.New(t, bot)` to snapshot registered routes. Each session has a dummy token, a fresh state store and its own HTTP client. Later route changes on the original bot do not affect the session.

Handler closures can still share state or call external services, including the original bot. Use `c.Send` and `c.Bot()` and inject test doubles for external dependencies.

## Session methods

| Method | Behavior |
| --- | --- |
| Send | Deliver a message with optional attachments. The default user has ID 1 in dialog 100. |
| Click | Press a uniquely labeled callback or message button on the latest card. |
| ExpectText | Consume the next send or edit and compare the exact text. |
| NextMessage | Consume the same queue to inspect the ID, edits, format, links or attachments. |
| ExpectNoMessage | Check that no sends or edits remain. |
| ExpectNotification | Consume the next nonempty callback notification. |
| ExpectDeleted | Check the next deleted message ID. |

Reading a message keeps its keyboard available. Notifications and deletions have separate queues. Run steps from the test goroutine and finish handler work synchronously.

## Groups and webhooks

The [group test](../examples/chat/main_test.go) uses NewGroup for chat metadata, AsUser to change the sender and ViaWebhook to route events through the HTTP handler in memory.

Each session models one chat. Unsupported API calls fail the test. The simulator does not reproduce the MAX interface, file uploads, scheduled delivery or public HTTPS delivery.

~~~sh
go test -v ./maxibottest ./examples/chat
go test -v ./examples/showcase -run '^TestOffline'
~~~
